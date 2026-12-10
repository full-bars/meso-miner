package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/urnetwork/connect"
)

// TestControlSocketStartAppliesQueueQueuedBeforeListen covers the window
// between the startup merge and the control socket listening. A set sent there
// finds no socket, so urnet-tools queues it and reports success; without the
// second read the provider would not apply it until the next restart.
func TestControlSocketStartAppliesQueueQueuedBeforeListen(t *testing.T) {
	// A unix socket path is capped near 108 bytes, and the default scratch
	// TMPDIR is deeper than that: use a short base for this one test.
	home := withTempHome(t)
	state := newControlState()
	path := writePendingOverrides(t, home, `[{"op":"set","key":"node_name","value":"nyc-7"}]`)

	// The socket's shutdown waiter runs until its context ends.
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cleanup, err := startControlSocket(ctx, state)
	if err != nil {
		t.Fatalf("startControlSocket: %v", err)
	}
	t.Cleanup(cleanup)

	applyQueueOnceControlSocketListens(state, time.Time{})

	if v, ok := state.get("node_name"); !ok || v != "nyc-7" {
		t.Fatalf("op queued before the socket listened was not applied: %q %v", v, ok)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("queue not consumed when the socket started listening: %v", err)
	}
}

// TestMergeToListenWindowMeasurement measures the provider's work between
// consuming the queue and listening: the window where a queued command used to
// wait for the next restart. It prints the number instead of asserting one, and
// every startup logs its own ("control socket listening <d> after the queue
// merge") so a slow host shows the real gap.
func TestMergeToListenWindowMeasurement(t *testing.T) {
	home := withTempHome(t)
	state := newControlState()
	writePendingOverrides(t, home, `[{"op":"set","key":"node_name","value":"nyc-7"}]`)

	// The tuning replay sets the process-wide TLS hello flag, so put it back.
	tlsBefore := connect.SetTlsClientHelloChrome(false)
	connect.SetTlsClientHelloChrome(tlsBefore)
	t.Cleanup(func() { connect.SetTlsClientHelloChrome(tlsBefore) })
	// So does the h3 replay.
	resetH3AutoForTest(t)
	h3Before, offerBefore, sendBefore := connect.H3Enabled(), connect.H3DatagramsEnabled(), connect.H3DatagramSendEnabled()
	t.Cleanup(func() {
		connect.SetH3Enabled(h3Before)
		connect.SetH3DatagramsEnabled(offerBefore)
		connect.SetH3DatagramSendEnabled(sendBefore)
	})

	// The clock starts once the merge has consumed the queue.
	mergePendingOverridesAtStartup(state)
	start := time.Now()
	queueMergedAt := start
	applyPersistedRuntimeTuning(state)
	initPersistentErrors()
	initMetricsCountersPersistence(false)
	initAuditRing()
	recordProcessStart(false, false)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cleanup, err := startControlSocket(ctx, state)
	if err != nil {
		t.Fatalf("startControlSocket: %v", err)
	}
	elapsed := time.Since(start)
	applyQueueOnceControlSocketListens(state, queueMergedAt)
	cleanup()

	t.Logf("merge-to-listen window: %s", elapsed.Round(time.Microsecond))
}
