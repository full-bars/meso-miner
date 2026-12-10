package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The socket refuses a "set" value over 4 KiB before it ever reaches the
// handler, so a queue file must hold the same cap: otherwise a value a CLI
// could not send over the socket would be applied from pending_overrides.json,
// and the operator would see a setting the socket's own grammar forbids.
func TestQueuedValueSizeCapMatchesTheSocket(t *testing.T) {
	const cap = maxControlSetValue
	cases := []struct {
		name    string
		size    int
		applied bool
	}{
		{name: "at the cap is accepted", size: cap, applied: true},
		{name: "one byte over the cap is refused", size: cap + 1, applied: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home, dir := claimTestDir(t)
			value := strings.Repeat("a", tc.size)
			writePendingOverrides(t, home, fmt.Sprintf(`[{"op":"set","key":"node_name","value":%q}]`, value))

			state := newControlState()
			mergePendingOverrides(state)
			got, ok := state.get("node_name")

			if tc.applied {
				if !ok || got != value {
					t.Fatalf("queued node_name of %d bytes = %q (%v), want it applied", tc.size, got, ok)
				}
				return
			}
			if ok {
				t.Fatalf("queued node_name of %d bytes was applied from the queue; the socket refuses that size", tc.size)
			}
			rejected := readRejectedFile(t, home)
			if len(rejected) != 1 {
				t.Fatalf("rejected archive = %+v, want the one oversized queued op", rejected)
			}
			if !strings.Contains(rejected[0].Reason, "value too large") {
				t.Fatalf("refusal reason = %q, want it to say the value is too large", rejected[0].Reason)
			}
			if _, err := os.Stat(filepath.Join(dir, controlQueueFile)); err == nil {
				t.Fatalf("the queue file is still in place after the merge")
			}
		})
	}
}
