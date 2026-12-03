package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLifetimePostStaleRecords(t *testing.T) {
	for _, mode := range []string{"dirty", "clean", "uncertain"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "lifetime.json")
			lm := loadLifetimeMetrics(path)
			lm.Add(15, 0, 0, 0, 0, 0, 0)
			lm.Flush()
			if err := lm.ResetTraffic(); err != nil {
				t.Fatal(err)
			}
			if err := lm.ResetTraffic(); err != nil {
				t.Fatal(err)
			}
			lm.AddMoved(5000)
			lm.Flush()
			old := persistedLifetimeMetrics{PQEOpens: 10}
			zero, epoch := uint64(0), uint64(1)
			old.MovedBytes, old.TrafficEpoch = &zero, &epoch
			blob, err := json.Marshal(old)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, blob, 0600); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "dirty":
				lm.Add(1, 0, 0, 0, 0, 0, 0)
				lm.Flush()
			case "clean":
				lm.syncTrafficEpoch()
				lm.Add(1, 0, 0, 0, 0, 0, 0)
				lm.Flush()
			case "uncertain":
				lm.uncertainCommit = true
				lm.dirty = true
				lm.Flush()
			}
			got := loadLifetimeMetrics(path)
			want := uint64(16)
			if mode == "uncertain" {
				want = 15
			}
			if got.PQEOpens != want || got.MovedBytes != 5000 || got.trafficEpoch != 2 {
				t.Fatalf("got pqe=%d moved=%d epoch=%d; want %d, 5000, 2", got.PQEOpens, got.MovedBytes, got.trafficEpoch, want)
			}
		})
	}
}

func TestLifetimePostAcceptNewerReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lifetime.json")
	lm := loadLifetimeMetrics(path)
	lm.Add(2, 0, 0, 0, 0, 0, 0)
	lm.AddMoved(5000)
	lm.Flush()
	peer := loadLifetimeMetrics(path)
	if err := peer.ResetTraffic(); err != nil {
		t.Fatal(err)
	}
	lm.syncTrafficEpoch()
	if lm.MovedBytes != 0 || lm.trafficEpoch != 1 {
		t.Fatalf("new reset was not adopted: moved=%d epoch=%d", lm.MovedBytes, lm.trafficEpoch)
	}
}
