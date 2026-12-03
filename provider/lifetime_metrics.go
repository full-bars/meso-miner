package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// lifetimeMetrics persists all-time counters across provider restarts.
//
// Everything here already exists as an in-memory counter somewhere (PQE
// opens, contracts acquired/denied, proxy recovered/lost transitions,
// cumulative billable); the problem was purely that process death erased
// them. This store holds the ALL-TIME totals: loaded once at startup as
// the pre-restart base, incremented by DELTA observations from the periodic
// collectors (never absolute assignments — a counter reset between ticks
// must not corrupt history), and flushed to disk throttled.
//
// File format is JSON under ~/.urnetwork/ (same home for fast_auth and
// pressure_status). Writes are atomic: temp file + rename, so a
// crash mid-write can never leave a half-written store. Flushes happen on a
// throttle (min interval between disk writes) plus a final flush on context
// cancellation; worst case a hard kill loses at most one throttle window of
// deltas — acceptable for operator-visible lifetime stats.
type lifetimeMetrics struct {
	mu sync.Mutex

	// Serializes sampling with reset and protects the baseline callback.
	trafficMu            sync.Mutex
	resetTrafficBaseline func()

	// Persistent totals (the authoritative numbers).
	PQEOpens      uint64 `json:"pqe_opens"`
	ClasOpens     uint64 `json:"clas_opens"`
	ContractsUp   uint64 `json:"contracts_acquired"`
	ContractsDeny uint64 `json:"contracts_denied"`
	ProxiesRecov  uint64 `json:"proxies_recovered"`
	ProxiesLost   uint64 `json:"proxies_lost"`
	BillableBytes uint64 `json:"billable_bytes"`
	MovedBytes    uint64 `json:"moved_bytes"`

	// Since is when these totals began accumulating, so a log line can say
	// what "all-time" actually covers. It is written once, when the store is
	// created, and never rewritten afterwards.
	//
	// SinceApprox marks a store that predates this field: its totals really
	// do start somewhere earlier, but nothing recorded where, so the start is
	// pinned to the first load that understood the field.
	Since       time.Time `json:"since,omitempty"`
	SinceApprox bool      `json:"since_approx,omitempty"`

	path            string
	dirty           bool
	committed       [8]uint64
	trafficEpoch    uint64
	trafficReanchor bool
	lastFlush       time.Time
	flushEvery      time.Duration
}

// lifetimeMetricsPath returns ~/.urnetwork/lifetime_metrics.json (created on
// first save).
func lifetimeMetricsPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".urnetwork", "lifetime_metrics.json")
}

// loadLifetimeMetrics reads the persisted store (empty store when absent or
// unreadable — a corrupt file resets counters rather than blocking the
// provider; these are operator-visible stats, not consensus state).
func loadLifetimeMetrics(path string) *lifetimeMetrics {
	lm := &lifetimeMetrics{path: path, flushEvery: 30 * time.Second, lastFlush: time.Now(), Since: time.Now()}
	if path == "" {
		return lm
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return lm // first boot or unreadable: start fresh, so "since" is now
	}
	var persisted struct {
		PQEOpens      uint64 `json:"pqe_opens"`
		ClasOpens     uint64 `json:"clas_opens"`
		ContractsUp   uint64 `json:"contracts_acquired"`
		ContractsDeny uint64 `json:"contracts_denied"`
		ProxiesRecov  uint64 `json:"proxies_recovered"`
		ProxiesLost   uint64 `json:"proxies_lost"`
		BillableBytes uint64 `json:"billable_bytes"`
		MovedBytes    uint64 `json:"moved_bytes"`
		TrafficEpoch  uint64 `json:"traffic_epoch,omitempty"`
		SavedAt       string `json:"saved_at"`
		Since         string `json:"since"`
		SinceApprox   bool   `json:"since_approx"`
	}
	if json.Unmarshal(data, &persisted) != nil {
		return lm
	}
	lm.PQEOpens = persisted.PQEOpens
	lm.ClasOpens = persisted.ClasOpens
	lm.ContractsUp = persisted.ContractsUp
	lm.ContractsDeny = persisted.ContractsDeny
	lm.ProxiesRecov = persisted.ProxiesRecov
	lm.ProxiesLost = persisted.ProxiesLost
	lm.BillableBytes = persisted.BillableBytes
	lm.MovedBytes = persisted.MovedBytes
	lm.trafficEpoch = persisted.TrafficEpoch
	lm.committed = lm.totalsLocked()
	// A store written before the field existed keeps its real totals but has
	// no recorded start: pin the start to now and say so, rather than
	// claiming a date the numbers do not cover.
	if since, perr := time.Parse(time.RFC3339, persisted.Since); perr == nil && !since.IsZero() {
		lm.Since = since
		lm.SinceApprox = persisted.SinceApprox
	} else {
		lm.SinceApprox = true
		// Persist the pinned start even if no counter ever moves: otherwise an
		// idle node never flushes, and every restart re-pins a slightly later
		// date while the totals stay put.
		lm.dirty = true
	}
	// Anchor the flush throttle to the last real save (not boot time), so a
	// quick restart doesn't delay the first persistence of new deltas by a
	// full throttle window after an already-stale file.
	if savedAt, perr := time.Parse(time.RFC3339, persisted.SavedAt); perr == nil {
		lm.lastFlush = savedAt
	}
	return lm
}

// Started reports when the lifetime totals began and whether that start is
// approximate. A false approximation means the date is exact; true means the
// totals include history from before this build recorded one.
func (lm *lifetimeMetrics) Started() (since time.Time, approx bool) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	return lm.Since, lm.SinceApprox
}

// sinceLabel renders a start time for an operator-facing log line, e.g.
// "since 2026-10-05 08:12 PDT". An approximate start says why it is one.
func sinceLabel(t time.Time, approx bool) string {
	if t.IsZero() {
		return "since unknown"
	}
	label := "since " + clockLabel(t)
	if approx {
		label += ", start approximate, totals include earlier history"
	}
	return label
}

// clockLabel renders an instant the way the operator-facing lines show it:
// local time with the zone, so "when did this start" needs no arithmetic.
func clockLabel(t time.Time) string {
	if t.IsZero() {
		return "unknown"
	}
	return t.Local().Format("2006-01-02 15:04 MST")
}

// Add applies positive deltas to named totals and marks the store dirty.
// Callers pass reset-guarded deltas; a fully-zero call is a cheap no-op
// that does NOT mark the store dirty (so idle nodes never rewrite the
// state file).
func (lm *lifetimeMetrics) Add(pqeOpens, clasOpens, contractsUp, contractsDeny, proxiesRecov, proxiesLost uint64, billableBytesDelta uint64) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if pqeOpens|clasOpens|contractsUp|contractsDeny|proxiesRecov|proxiesLost|billableBytesDelta == 0 {
		return
	}
	lm.PQEOpens += pqeOpens
	lm.ClasOpens += clasOpens
	lm.ContractsUp += contractsUp
	lm.ContractsDeny += contractsDeny
	lm.ProxiesRecov += proxiesRecov
	lm.ProxiesLost += proxiesLost
	lm.BillableBytes += billableBytesDelta
	lm.dirty = true
}

// MaybeFlush writes the store to disk if it is dirty and the flush throttle
// has elapsed. Returns whether a write happened.
func (lm *lifetimeMetrics) MaybeFlush(now time.Time) bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if !lm.dirty || lm.path == "" {
		return false
	}
	if !lm.lastFlush.IsZero() && now.Sub(lm.lastFlush) < lm.flushEvery {
		return false
	}
	if err := lm.writeLocked(); err != nil {
		return false // keep dirty; retry next tick
	}
	lm.dirty = false
	lm.lastFlush = now
	return true
}

// Flush forces a write (shutdown path).
func (lm *lifetimeMetrics) Flush() {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if !lm.dirty || lm.path == "" {
		return
	}
	if lm.writeLocked() == nil {
		lm.dirty = false
	}
}

// writeLocked performs the atomic temp+rename write. Caller holds mu.
func (lm *lifetimeMetrics) writeLocked() error { return lm.writeMergedLocked(false) }

func (lm *lifetimeMetrics) totalsLocked() [8]uint64 {
	return [8]uint64{lm.PQEOpens, lm.ClasOpens, lm.ContractsUp, lm.ContractsDeny, lm.ProxiesRecov, lm.ProxiesLost, lm.BillableBytes, lm.MovedBytes}
}

// writeMergedLocked serializes writers across provider processes and merges only
// deltas not previously saved by this process. Reset generations prevent an
// older process from restoring traffic cleared by a newer one.
func (lm *lifetimeMetrics) writeMergedLocked(reset bool) error {
	if err := os.MkdirAll(filepath.Dir(lm.path), 0o700); err != nil {
		return err
	}
	release, err := acquireJWTStoreLock(lm.path)
	if err != nil {
		return err
	}
	defer release()
	disk := loadLifetimeMetrics(lm.path)
	local := lm.totalsLocked()
	merged := disk.totalsLocked()
	for i := range merged {
		if i >= 6 && (reset || disk.trafficEpoch != lm.trafficEpoch) {
			continue
		}
		if local[i] >= lm.committed[i] {
			merged[i] += local[i] - lm.committed[i]
		}
	}
	if reset {
		merged[6], merged[7] = 0, 0
		disk.trafficEpoch++
	}
	// Preserve the existing start date when another process created the file.
	if _, err := os.Stat(lm.path); err == nil {
		lm.Since, lm.SinceApprox = disk.Since, disk.SinceApprox
	}
	// A zero Since must stay empty: time.Time marshals its zero value as
	// year 1, which would come back as an exact start on the next load.
	sinceValue := ""
	if !lm.Since.IsZero() {
		sinceValue = lm.Since.UTC().Format(time.RFC3339)
	}
	blob, err := json.MarshalIndent(struct {
		PQEOpens      uint64 `json:"pqe_opens"`
		ClasOpens     uint64 `json:"clas_opens"`
		ContractsUp   uint64 `json:"contracts_acquired"`
		ContractsDeny uint64 `json:"contracts_denied"`
		ProxiesRecov  uint64 `json:"proxies_recovered"`
		ProxiesLost   uint64 `json:"proxies_lost"`
		BillableBytes uint64 `json:"billable_bytes"`
		MovedBytes    uint64 `json:"moved_bytes"`
		TrafficEpoch  uint64 `json:"traffic_epoch,omitempty"`
		SavedAt       string `json:"saved_at"`
		Since         string `json:"since,omitempty"`
		SinceApprox   bool   `json:"since_approx,omitempty"`
	}{
		PQEOpens:      merged[0],
		ClasOpens:     merged[1],
		ContractsUp:   merged[2],
		ContractsDeny: merged[3],
		ProxiesRecov:  merged[4],
		ProxiesLost:   merged[5],
		BillableBytes: merged[6],
		MovedBytes:    merged[7],
		TrafficEpoch:  disk.trafficEpoch,
		SavedAt:       time.Now().UTC().Format(time.RFC3339),
		Since:         sinceValue,
		SinceApprox:   lm.SinceApprox,
	}, "", " ")
	if err != nil {
		return err
	}
	tmp := lm.path + ".tmp"
	if err := os.WriteFile(tmp, blob, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, lm.path); err != nil {
		return err
	}
	lm.PQEOpens, lm.ClasOpens, lm.ContractsUp, lm.ContractsDeny = merged[0], merged[1], merged[2], merged[3]
	lm.ProxiesRecov, lm.ProxiesLost, lm.BillableBytes, lm.MovedBytes = merged[4], merged[5], merged[6], merged[7]
	if !reset && lm.trafficEpoch != disk.trafficEpoch {
		lm.trafficReanchor = true
	}
	lm.committed, lm.trafficEpoch = merged, disk.trafficEpoch
	return nil
}

// Snapshot returns a copy of the current totals for logging.
func (lm *lifetimeMetrics) Snapshot() (pqe, clas, up, deny, recov, lost, bytes uint64) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	return lm.PQEOpens, lm.ClasOpens, lm.ContractsUp, lm.ContractsDeny,
		lm.ProxiesRecov, lm.ProxiesLost, lm.BillableBytes
}

// AddMoved adds reset-guarded traffic deltas to the persistent total.
func (lm *lifetimeMetrics) AddMoved(delta uint64) {
	if delta == 0 {
		return
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.MovedBytes += delta
	lm.dirty = true
}

func (lm *lifetimeMetrics) TrafficTotals() (billable, moved uint64) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	return lm.BillableBytes, lm.MovedBytes
}

// syncTrafficEpoch observes a reset made by another live process. The caller
// holds trafficMu, so the collector can reanchor before sampling again.
func (lm *lifetimeMetrics) syncTrafficEpoch() {
	if lm.path == "" {
		return
	}
	data, err := os.ReadFile(lm.path)
	if err != nil {
		return
	}
	var state struct {
		TrafficEpoch uint64 `json:"traffic_epoch"`
	}
	if json.Unmarshal(data, &state) != nil {
		return
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if state.TrafficEpoch != lm.trafficEpoch {
		if lm.writeMergedLocked(false) != nil {
			return
		}
		lm.dirty = false
		lm.lastFlush = time.Now()
	}
	if lm.trafficReanchor && lm.resetTrafficBaseline != nil {
		lm.resetTrafficBaseline()
		lm.trafficReanchor = false
	}
}

// ResetTraffic persists the reset before returning, restoring memory on failure.
func (lm *lifetimeMetrics) ResetTraffic() error {
	lm.trafficMu.Lock()
	defer lm.trafficMu.Unlock()
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if lm.path == "" {
		return os.ErrInvalid
	}
	if err := lm.writeMergedLocked(true); err != nil {
		return err
	}
	lm.dirty = false
	lm.lastFlush = time.Now()
	if lm.resetTrafficBaseline != nil {
		lm.resetTrafficBaseline()
	}
	return nil
}
