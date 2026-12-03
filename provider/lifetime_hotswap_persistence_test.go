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
