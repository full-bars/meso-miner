package main

import (
	"path/filepath"
	"testing"
)

func TestLifetimeConcurrentWritersMergeDeltas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lifetime.json")
	a, b := loadLifetimeMetrics(path), loadLifetimeMetrics(path)
	a.Add(1, 0, 0, 0, 0, 0, 10)
	b.Add(2, 0, 0, 0, 0, 0, 20)
	a.Flush()
	b.Flush()
	a.Add(4, 0, 0, 0, 0, 0, 40)
	a.Flush()
	got := loadLifetimeMetrics(path)
	pqe, _, _, _, _, _, billed := got.Snapshot()
	if pqe != 7 || billed != 70 {
		t.Fatalf("merged pqe=%d billed=%d", pqe, billed)
	}
}

func TestLifetimeResetRejectsStaleTraffic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lifetime.json")
	a, b := loadLifetimeMetrics(path), loadLifetimeMetrics(path)
	a.Add(1, 0, 0, 0, 0, 0, 10)
	b.Add(2, 0, 0, 0, 0, 0, 20)
	a.Flush()
	if err := a.ResetTraffic(); err != nil {
		t.Fatal(err)
	}
	b.Flush()
	got := loadLifetimeMetrics(path)
	pqe, _, _, _, _, _, billed := got.Snapshot()
	if pqe != 3 || billed != 0 {
		t.Fatalf("after reset pqe=%d billed=%d", pqe, billed)
	}
}

func TestLifetimeTrafficDeltaFirstSample(t *testing.T) {
	if got := lifetimeTrafficDelta(100, 0, false); got != 100 {
		t.Fatalf("first sample = %d", got)
	}
	if got := lifetimeTrafficDelta(140, 100, true); got != 40 {
		t.Fatalf("next sample = %d", got)
	}
	if got := lifetimeTrafficDelta(3, 100, true); got != 0 {
		t.Fatalf("counter reset = %d", got)
	}
}
