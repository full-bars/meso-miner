package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A store path that cannot be read as a store (a directory here) is refused
// before any write is attempted: nothing is counted, nothing is logged, no
// temp file is left and the path is left as it was.
func TestJWTStoreUnreadablePathRefused(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "target")
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	s := newClientJWTStore(p)
	var putErr error
	out := captureTlog(t, func() {
		putErr = s.Put("x", clientJWTEntry{MintedAt: time.Now()})
	})
	if putErr == nil {
		t.Fatal("expected failure")
	}
	if s.flushes != 0 || strings.Contains(out, "[jwt-store] write") {
		t.Fatalf("refused write counted as completed: flushes=%d log=%s", s.flushes, out)
	}
	matches, err := filepath.Glob(filepath.Join(dir, ".client_jwts-*.tmp"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("temp file leaked: %v, %v", matches, err)
	}
	if info, err := os.Stat(p); err != nil || !info.IsDir() {
		t.Fatalf("refused write changed the store path: %v %v", info, err)
	}
}

func TestJWTStorePrunedDiskEntriesStayPruned(t *testing.T) {
	p := filepath.Join(t.TempDir(), "store")
	now := time.Now()
	fresh := clientJWTEntry{MintedAt: now}
	stale := clientJWTEntry{MintedAt: now.Add(-clientJWTStaleAfter - time.Hour)}
	b, err := json.MarshalIndent(map[string]clientJWTEntry{"fresh": fresh, "stale": stale, "legacy": {}}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	s := newClientJWTStore(p)
	s.configured = map[string]struct{}{}
	if err := s.Put("new", fresh); err != nil {
		t.Fatal(err)
	}
	b, err = os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]clientJWTEntry
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["stale"]; ok {
		t.Fatal("stale disk entry resurrected")
	}
	if _, ok := got["legacy"]; !ok {
		t.Fatal("legacy entry removed")
	}
	if !got["new"].MintedAt.Equal(fresh.MintedAt) {
		t.Fatal("mint time changed")
	}
}
