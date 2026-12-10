//go:build unix

package urnettools

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestReadProviderStateRefusesANonRegularFile(t *testing.T) {
	dir := t.TempDir()
	p := Provider{StateDir: dir}
	state := filepath.Join(dir, providerStateFile)
	if err := os.Mkdir(state, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := readPinnedStateFile(p, providerStateFile, 1024); err == nil {
		t.Fatal("a directory was read as a file")
	}
	if err := os.Remove(state); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(state, 0o600); err != nil {
		t.Skipf("no fifo here: %v", err)
	}
	done := make(chan error, 1)
	go func() { _, err := readPinnedStateFile(p, providerStateFile, 1024); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a fifo was read as a file")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reading the provider state blocked on a fifo")
	}
}

func TestQueryControlOverrideDoesNotBlockOnAFifoQueue(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pending_overrides.json"), 0o600); err != nil {
		t.Skipf("no fifo here: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _, _, _ = queryControlOverride(Provider{StateDir: dir}, "node_name")
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("queryControlOverride blocked on a fifo queue")
	}
}
