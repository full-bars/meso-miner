package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/urnetwork/connect"
)

// clientIdentityTracker counts distinct NAT source IDs observed during NAT traffic.
// Digests and their latest observation persist; this grows with the
// number of distinct clients, and cannot recover history before tracking began.
const clientIdentityShardCount = 256

type clientIdentityShard struct {
	mu      sync.Mutex
	clients map[string]time.Time
	keys    map[connect.Id]clientIdentityCacheEntry
}
type clientIdentityTracker struct {
	mu                  sync.RWMutex // protects salt and since; never held over disk I/O
	flushMu             sync.Mutex
	path                string
	data                clientIdentityData // metadata only; clients live in shards
	shards              [clientIdentityShardCount]clientIdentityShard
	generation          atomic.Uint64
	persistedGeneration uint64 // protected by flushMu
}

type clientIdentityCacheEntry struct {
	key  string
	last time.Time
}

const clientIdentityCacheLimit = 16
const clientIdentityObservationInterval = time.Second

type clientIdentityData struct {
	Version int                  `json:"version"`
	Salt    string               `json:"salt"`
	Since   time.Time            `json:"since"`
	Clients map[string]time.Time `json:"clients"`
}

type clientIdentityCounts struct {
	Lifetime, Hour, Day int
	Since               time.Time
}

func freshClientIdentityData(now time.Time) (clientIdentityData, error) {
	var salt [32]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return clientIdentityData{}, err
	}
	return clientIdentityData{Version: 1, Salt: hex.EncodeToString(salt[:]), Since: now, Clients: make(map[string]time.Time)}, nil
}

func readClientIdentityData(path string) (clientIdentityData, error) {
	var data clientIdentityData
	b, err := os.ReadFile(path)
	if err != nil {
		return data, err
	}
	if err = json.Unmarshal(b, &data); err != nil {
		return data, fmt.Errorf("client identity store: %w", err)
	}
	salt, err := hex.DecodeString(data.Salt)
	if err != nil || len(salt) != 32 || data.Version != 1 || data.Clients == nil || data.Since.IsZero() {
		return data, fmt.Errorf("invalid client identity store")
	}
	for key := range data.Clients {
		decoded, err := hex.DecodeString(key)
		if err != nil || len(decoded) != sha256.Size {
			return data, fmt.Errorf("invalid client identity digest")
		}
	}
	return data, nil
}

func loadClientIdentityTracker(path string, now time.Time) (*clientIdentityTracker, error) {
	t := &clientIdentityTracker{path: path}
	if path == "" {
		var err error
		t.data, err = freshClientIdentityData(now)
		if err == nil {
			t.installInitial()
		}
		return t, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	unlock, err := acquirePendingOverridesLock(path)
	if err != nil {
		return nil, err
	}
	defer unlock()
	t.data, err = readClientIdentityData(path)
	if os.IsNotExist(err) {
		t.data, err = freshClientIdentityData(now)
		if err == nil {
			err = writeClientIdentityData(path, t.data)
		}
	}
	if err != nil {
		return nil, err
	}
	t.installInitial()
	return t, nil
}

func (t *clientIdentityTracker) installInitial() {
	for key, at := range t.data.Clients {
		shard := &t.shards[identityShard(key)]
		if shard.clients == nil {
			shard.clients = make(map[string]time.Time)
		}
		shard.clients[key] = at
	}
	t.data.Clients = nil
}

func identityShard(key string) byte {
	b, _ := hex.DecodeString(key[:2])
	return b[0]
}

func (t *clientIdentityTracker) Observe(id connect.Id, at time.Time) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	salt, _ := hex.DecodeString(t.data.Salt)
	h := sha256.New()
	h.Write(salt)
	h.Write(id[:])
	digest := h.Sum(nil)
	shard := &t.shards[digest[0]]
	shard.mu.Lock()
	defer shard.mu.Unlock()
	if shard.keys == nil {
		shard.keys = make(map[connect.Id]clientIdentityCacheEntry)
	}
	entry, ok := shard.keys[id]
	if ok && !at.Before(entry.last) && at.Sub(entry.last) < clientIdentityObservationInterval {
		return
	}
	if !ok {
		if len(shard.keys) >= clientIdentityCacheLimit {
			clear(shard.keys)
		}
		entry.key = hex.EncodeToString(digest)
	}
	if at.After(entry.last) {
		entry.last = at
	}
	shard.keys[id] = entry
	if shard.clients == nil {
		shard.clients = make(map[string]time.Time)
	}
	if prev, ok := shard.clients[entry.key]; !ok || at.After(prev) {
		shard.clients[entry.key] = at
		t.generation.Add(1)
	}
}

func (t *clientIdentityTracker) Snapshot(now time.Time) clientIdentityCounts {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := clientIdentityCounts{Since: t.data.Since}
	for i := range t.shards {
		shard := &t.shards[i]
		shard.mu.Lock()
		out.Lifetime += len(shard.clients)
		for _, at := range shard.clients {
			if at.After(now) {
				continue
			}
			if at.After(now.Add(-24 * time.Hour)) {
				out.Day++
			}
			if at.After(now.Add(-time.Hour)) {
				out.Hour++
			}
		}
		shard.mu.Unlock()
	}
	return out
}

func (t *clientIdentityTracker) copyData() clientIdentityData {
	t.mu.RLock()
	defer t.mu.RUnlock()
	data := t.data
	data.Clients = make(map[string]time.Time)
	for i := range t.shards {
		shard := &t.shards[i]
		shard.mu.Lock()
		for key, at := range shard.clients {
			data.Clients[key] = at
		}
		shard.mu.Unlock()
	}
	return data
}

func cloneClientIdentityData(data clientIdentityData) clientIdentityData {
	copyData := data
	copyData.Clients = make(map[string]time.Time, len(data.Clients))
	for k, v := range data.Clients {
		copyData.Clients[k] = v
	}
	return copyData
}

func mergeClientIdentityData(dst *clientIdentityData, src clientIdentityData) {
	for key, at := range src.Clients {
		if src.Since.Before(dst.Since) && !at.After(dst.Since) {
			continue
		}
		if prev, ok := dst.Clients[key]; !ok || at.After(prev) {
			dst.Clients[key] = at
		}
	}
}

func (t *clientIdentityTracker) Reset(now time.Time) error {
	t.flushMu.Lock()
	defer t.flushMu.Unlock()
	t.mu.RLock()
	data := t.data
	t.mu.RUnlock()
	if t.path != "" {
		unlock, err := acquirePendingOverridesLock(t.path)
		if err != nil {
			return err
		}
		defer unlock()
		data, err = readClientIdentityData(t.path)
		if err != nil {
			return err
		}
		data.Since = now
		data.Clients = make(map[string]time.Time)
		if err := writeClientIdentityData(t.path, data); err != nil {
			return err
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := range t.shards {
		shard := &t.shards[i]
		shard.mu.Lock()
		for key, at := range shard.clients {
			if !at.After(now) {
				delete(shard.clients, key)
			}
		}
		shard.keys = nil
		shard.mu.Unlock()
	}
	data.Since = now
	data.Clients = nil
	t.data = data
	t.generation.Add(1)
	return nil
}

func (t *clientIdentityTracker) Flush() error {
	t.flushMu.Lock()
	defer t.flushMu.Unlock()
	if t.path == "" {
		return nil
	}
	generation := t.generation.Load()
	local := t.copyData()
	unlock, err := acquirePendingOverridesLock(t.path)
	if err != nil {
		return err
	}
	defer unlock()
	disk, err := readClientIdentityData(t.path)
	if err != nil {
		return err
	}
	if disk.Salt != local.Salt {
		return fmt.Errorf("client identity store salt changed")
	}
	if local.Since.After(disk.Since) {
		return fmt.Errorf("client identity store reset timestamp moved backwards")
	}
	mergeClientIdentityData(&disk, local)
	if generation != t.persistedGeneration {
		if err := writeClientIdentityData(t.path, disk); err != nil {
			return err
		}
		t.persistedGeneration = generation
	}
	// Merge one shard at a time, preserving traffic received during the write.
	// The metadata lock prevents reset from changing the epoch mid-reconcile.
	t.mu.Lock()
	oldSince := t.data.Since
	t.data.Since = disk.Since
	t.mu.Unlock()
	for i := range t.shards {
		shard := &t.shards[i]
		shard.mu.Lock()
		if oldSince.Before(disk.Since) {
			for key, at := range shard.clients {
				if !at.After(disk.Since) {
					delete(shard.clients, key)
				}
			}
			shard.keys = nil
		}
		shard.mu.Unlock()
	}
	for key, at := range disk.Clients {
		shard := &t.shards[identityShard(key)]
		shard.mu.Lock()
		if shard.clients == nil {
			shard.clients = make(map[string]time.Time)
		}
		if prev, ok := shard.clients[key]; !ok || at.After(prev) {
			shard.clients[key] = at
		}
		shard.mu.Unlock()
	}
	return nil
}

func writeClientIdentityData(path string, data clientIdentityData) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".client-identities-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	return nil
}
