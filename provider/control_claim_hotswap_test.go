package main

import (
	"os"
	"runtime"
	"testing"
)

// A hot-swap hands the state directory to a successor that loads
// provider_state.json fresh. The receipts have to survive that reload and every
// persist on the way, or the successor sees a claimed file with no proof it
// landed and either replays it over a newer acknowledged value or leaves it in
// place forever.
func TestHotSwapReloadKeepsClaimReceipts(t *testing.T) {
	home, dir := claimTestDir(t)
	writePendingOverrides(t, home, `[{"op":"set","key":"proxy_url_max","value":"7"}]`)

	// A failed delete leaves the receipted claimed file behind, which is the
	// state a handoff can catch: the successor's merge has to remove it
	// without applying it again.
	controlClaimStageHook = func(stage string, claim *controlClaimFile) error {
		if stage == controlClaimBeforeDelete {
			return os.ErrPermission
		}
		return nil
	}
	t.Cleanup(func() { controlClaimStageHook = nil })
	parent := newControlState()
	mergePendingOverrides(parent)
	claimPath := onlyClaimPath(t, dir)
	if parent.appliedClaims == nil || len(parent.appliedClaims.Receipts) != 1 {
		t.Fatalf("parent receipts = %+v, want one", parent.appliedClaims)
	}

	// The successor loads the state the parent persisted. This is the hot-swap
	// reload: the receipts are part of the envelope, not of the process.
	controlClaimStageHook = nil
	successor, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if successor.appliedClaims == nil || successor.appliedClaims.HighWater != 1 ||
		len(successor.appliedClaims.Receipts) != 1 {
		t.Fatalf("successor receipts after the reload = %+v, want the parent's", successor.appliedClaims)
	}
	if v, ok := successor.get("proxy_url_max"); !ok || v != "7" {
		t.Fatalf("successor value = %q (%v), want 7", v, ok)
	}

	// A persist after the reload writes the successor's whole envelope,
	// receipts included: that is the half of the handoff a crash between two
	// persists would expose.
	if err := successor.persist(); err != nil {
		t.Fatalf("persist: %v", err)
	}
	reloaded, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if reloaded.appliedClaims == nil || len(reloaded.appliedClaims.Receipts) != 1 {
		t.Fatalf("receipts after a persist = %+v, want the claim receipt", reloaded.appliedClaims)
	}

	// A value written after the batch landed. A replay of the claimed file
	// would put its 7 back.
	if err := reloaded.setWithValue("proxy_url_max", "8", SourcePending); err != nil {
		t.Fatalf("set the newer value: %v", err)
	}
	if err := reloaded.persist(); err != nil {
		t.Fatalf("persist the newer value: %v", err)
	}

	// A socket mutation now drains the receipted file itself: it is removed
	// without its ops being applied again, and the newer value stays.
	if resp := handleControlRequest(reloaded, controlRequest{Cmd: "set", Key: "node_name", Value: "nyc-1"}); !resp.OK {
		t.Fatalf("set after the reload was refused: %+v", resp)
	}
	if _, err := os.Stat(claimPath); !os.IsNotExist(err) {
		t.Fatalf("the socket mutation left the receipted claimed file on disk: %v", err)
	}

	// The next merge has nothing to replay, and the newer values stay.
	if applied := mergePendingOverrides(reloaded); len(applied) != 0 {
		t.Fatalf("the successor replayed the receipted batch: %+v", applied)
	}
	if _, err := os.Stat(claimPath); !os.IsNotExist(err) {
		t.Fatalf("receipted claimed file survived the successor's merge: %v", err)
	}
	if v, ok := reloaded.get("proxy_url_max"); !ok || v != "8" {
		t.Fatalf("value after the successor's merge = %q (%v), want 8", v, ok)
	}
	if v, ok := reloaded.get("node_name"); !ok || v != "nyc-1" {
		t.Fatalf("node_name after the successor's merge = %q (%v), want nyc-1", v, ok)
	}

	// And a second restart still agrees: no claims, no queue, same values.
	second, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if applied := mergePendingOverrides(second); len(applied) != 0 {
		t.Fatalf("second restart replayed %+v", applied)
	}
	if v, ok := second.get("proxy_url_max"); !ok || v != "8" {
		t.Fatalf("second restart proxy_url_max = %q (%v), want 8", v, ok)
	}
}

// The in-process reload a hot-swap candidate runs (replaceAllWithMetaAndClaims)
// replaces the value maps on the live controlState. It has to adopt the claim
// receipts too, or the candidate's next persist would drop the proof that a
// claimed file already landed and the file would be replayed on the restart
// after that.
func TestHotSwapInProcessAdoptCarriesClaimReceipts(t *testing.T) {
	home, dir := claimTestDir(t)
	writePendingOverrides(t, home, `[{"op":"set","key":"proxy_url_max","value":"7"}]`)

	controlClaimStageHook = func(stage string, claim *controlClaimFile) error {
		if stage == controlClaimBeforeDelete {
			return os.ErrPermission
		}
		return nil
	}
	t.Cleanup(func() { controlClaimStageHook = nil })
	parent := newControlState()
	mergePendingOverrides(parent)
	claimPath := onlyClaimPath(t, dir)

	// The candidate loads the parent's persisted state and adopts it in place,
	// exactly as the takeover path does.
	controlClaimStageHook = nil
	reloaded, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	candidate := newControlState()
	candidate.replaceAllWithMetaAndClaims(reloaded.values, reloaded.meta, reloaded.appliedClaims, reloaded.superseded, reloaded.supersededKeys)
	if candidate.claimReceipts() == nil || len(candidate.claimReceipts().Receipts) != 1 {
		t.Fatalf("adopted receipts = %+v, want the parent's", candidate.claimReceipts())
	}
	if err := candidate.persist(); err != nil {
		t.Fatalf("persist after the adopt: %v", err)
	}

	// The state the candidate writes keeps the receipt, so the merge removes
	// the file instead of replaying it.
	restarted, err := loadControlState()
	if err != nil {
		t.Fatalf("loadControlState: %v", err)
	}
	if restarted.appliedClaims == nil || len(restarted.appliedClaims.Receipts) != 1 {
		t.Fatalf("receipts after the candidate's persist = %+v, want one", restarted.appliedClaims)
	}
	if applied := mergePendingOverrides(restarted); len(applied) != 0 {
		t.Fatalf("the candidate's state replayed the receipted batch: %+v", applied)
	}
	if _, err := os.Stat(claimPath); !os.IsNotExist(err) {
		t.Fatalf("receipted claimed file survived the merge: %v", err)
	}
}

// A socket write the parent acknowledged while an unprovable claim held an
// older value records the supersession by key and sequence. The takeover's
// in-process adopt replaces the value maps on the live state, so it has to
// adopt those records too: the candidate's next persist otherwise writes its
// spawn-time (empty) list and the older claimed value replays on the restart
// after that.
func TestHotSwapAdoptCarriesSupersessionRecords(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("os.Chmod(0) does not deny reads on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("needs non-root for EACCES")
	}
	_, dir := claimTestDir(t)
	stubLiveSideEffect(t)
	claim := controlClaimPath(dir, 1, "00112233445566778899aabbccddeeff")
	if err := os.WriteFile(claim, []byte(`[{"op":"set","key":"node_name","value":"old"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(claim, 0); err != nil {
		t.Fatal(err)
	}
	candidate := newControlState() // spawn-time snapshot, before the parent's write
	parent := newControlState()
	if resp := handleControlRequest(parent, controlRequest{Cmd: "set", Key: "node_name", Value: "new"}); !resp.OK {
		t.Fatalf("parent set refused: %+v", resp)
	}
	reloaded, err := loadControlState()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("reloaded records: keys=%+v ops=%+v", reloaded.supersededKeys, reloaded.superseded)
	if len(reloaded.supersededKeys) != 1 || reloaded.supersededKeys[0].Key != "node_name" {
		t.Fatalf("reloaded key records = %+v, want node_name supersession", reloaded.supersededKeys)
	}
	if _, err := os.Stat(claim); err != nil {
		t.Fatalf("parent's claim is absent before adoption is persisted: %v", err)
	}
	candidate.replaceAllWithMetaAndClaims(reloaded.values, reloaded.meta, reloaded.appliedClaims, reloaded.superseded, reloaded.supersededKeys)
	if err := candidate.persist(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(claim, 0o600); err != nil {
		t.Fatal(err)
	}
	restarted, err := loadControlState()
	if err != nil {
		t.Fatal(err)
	}
	mergePendingOverrides(restarted)
	if v, _ := restarted.get("node_name"); v != "new" {
		t.Errorf("after the takeover's persist the older claimed node_name=%q replayed over the parent's acknowledged new", v)
	}
}
