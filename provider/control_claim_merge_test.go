package main

import (
	"os"
	"path/filepath"
	"testing"
)

// claimTestDir points HOME at a fresh state dir and returns it after creating
// ~/.urnetwork, because a test that plants a claimed file writes into it before
// any merge has made the directory.
func claimTestDir(t *testing.T) (string, string) {
	t.Helper()
	home := withTempHome(t)
	dir := filepath.Join(home, ".urnetwork")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("mkdir state dir: %v", err)
	}
	return home, dir
}

// A queued op is applied from a claimed file, never from the queue in place:
// the queue is renamed first, so a crash in the middle leaves a file the next
// start can tell apart from a fresh command. The receipt is persisted with the
// value and the claimed file is removed once it is.
func TestMergeClaimsTheQueueBeforeApplyingIt(t *testing.T) {
	home, dir := claimTestDir(t)
	writePendingOverrides(t, home, `[{"op":"set","key":"proxy_url_max","value":"7"}]`)

	state := newControlState()
	applied := mergePendingOverrides(state)
	if len(applied) != 1 || applied[0].Key != "proxy_url_max" || applied[0].Value != "7" {
		t.Fatalf("applied = %+v, want the one queued op", applied)
	}
	if v, ok := state.get("proxy_url_max"); !ok || v != "7" {
		t.Fatalf("value = %q (%v), want 7", v, ok)
	}
	if claims, err := listControlClaims(dir); err != nil || len(claims) != 0 {
		t.Fatalf("claimed files after the commit = %+v (err %v), want none", claims, err)
	}
	reloaded, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if v, ok := reloaded.get("proxy_url_max"); !ok || v != "7" {
		t.Fatalf("persisted value = %q (%v), want 7", v, ok)
	}
	if reloaded.appliedClaims == nil || len(reloaded.appliedClaims.Receipts) != 1 ||
		reloaded.appliedClaims.Receipts[0].Seq != 1 || reloaded.appliedClaims.HighWater != 1 {
		t.Fatalf("receipts = %+v, want sequence 1 with high-water 1", reloaded.appliedClaims)
	}

	// A second start applies nothing: there is no queue and no claimed file.
	reloaded2, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if applied := mergePendingOverrides(reloaded2); len(applied) != 0 {
		t.Fatalf("second start applied %+v, want nothing", applied)
	}
}

// The merge applies values under txMu and hands the live part back: a carrier
// restart drains roles and must never run inside that lock.
func TestMergeReturnsLiveEffectsWithoutRunningThem(t *testing.T) {
	home := withTempHome(t)
	writePendingOverrides(t, home, `[{"op":"set","key":"gomemlimit","value":"512MiB"},{"op":"set","key":"extender_udp443","value":"off"}]`)
	calls := stubLiveSideEffect(t)
	restarts := 0
	orig := restartExtenderCarriers
	restartExtenderCarriers = func() error {
		restarts++
		return nil
	}
	t.Cleanup(func() { restartExtenderCarriers = orig })

	state := newControlState()
	applied := mergePendingOverrides(state)
	if len(calls()) != 0 || restarts != 0 {
		t.Fatalf("merge ran the live part itself: %d live apply(s), %d restart(s)", len(calls()), restarts)
	}
	if len(applied) != 2 || !applied[1].RestartCarrier {
		t.Fatalf("applied = %+v, want two ops with the carrier restart on the second", applied)
	}

	applyMergedOverrideEffects(state, applied)
	if got := calls(); len(got) != 2 || got[0].Key != "gomemlimit" || got[1].Key != "extender_udp443" {
		t.Fatalf("live applies after the caller ran them = %+v", got)
	}
	if restarts != 1 {
		t.Fatalf("carrier restarts = %d, want 1", restarts)
	}
}

// Claimed files are applied in sequence order, not in readdir or name order,
// and the fresh queue is claimed and applied last. An operator's two batches
// therefore land in the order the commands were accepted.
func TestMergeAppliesClaimedFilesInSequenceOrder(t *testing.T) {
	home, dir := claimTestDir(t)
	const idEarly = "11111111111111111111111111111111"
	const idLate = "22222222222222222222222222222222"
	if err := os.WriteFile(controlClaimPath(dir, 2, idLate),
		[]byte(`[{"op":"set","key":"proxy_url_max","value":"9"}]`), 0o600); err != nil {
		t.Fatalf("write second claim: %v", err)
	}
	if err := os.WriteFile(controlClaimPath(dir, 1, idEarly),
		[]byte(`[{"op":"set","key":"proxy_url_max","value":"7"}]`), 0o600); err != nil {
		t.Fatalf("write first claim: %v", err)
	}
	writePendingOverrides(t, home, `[{"op":"set","key":"proxy_url_max","value":"11"}]`)

	state := newControlState()
	applied := mergePendingOverrides(state)

	var values []string
	for _, op := range applied {
		values = append(values, op.Value)
	}
	if len(values) != 3 || values[0] != "7" || values[1] != "9" || values[2] != "11" {
		t.Fatalf("applied order = %v, want 7, 9, 11", values)
	}
	if v, ok := state.get("proxy_url_max"); !ok || v != "11" {
		t.Fatalf("final value = %q (%v), want the last batch's 11", v, ok)
	}
	if claims, err := listControlClaims(dir); err != nil || len(claims) != 0 {
		t.Fatalf("claimed files after the batches = %+v (err %v), want none", claims, err)
	}
	reloaded, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if reloaded.appliedClaims == nil || reloaded.appliedClaims.HighWater != 3 {
		t.Fatalf("high-water after three batches = %+v, want 3", reloaded.appliedClaims)
	}
}
