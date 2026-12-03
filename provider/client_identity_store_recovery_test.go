package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/urnetwork/connect"
)

func TestClientIdentityDeletedStoreRejectsStalePeerRebuild(t *testing.T) {
	now := time.Unix(1000000, 0).UTC()
	path := filepath.Join(t.TempDir(), "identities.json")
	a, err := loadClientIdentityTracker(path, now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := loadClientIdentityTracker(path, now)
	if err != nil {
		t.Fatal(err)
	}
	b.Observe(connect.Id{1}, now)
	if err := a.Reset(now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := b.Flush(); err == nil {
		t.Fatal("stale peer rebuilt a deleted store")
	}
	if err := b.Reset(now.Add(time.Minute)); err == nil {
		t.Fatal("reset recreated a deleted store")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("store recreated: %v", err)
	}
}
