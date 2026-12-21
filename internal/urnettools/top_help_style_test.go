package urnettools

import (
	"strings"
	"testing"

)

// The top command help names the popup keys as blend-style bindings and keeps
// the split-style S capability scan explicit.
func TestTopCobraHelpLabelsBlendPopupKeys(t *testing.T) {
	out := captureStderr(t, func() {
		if err := Run([]string{"top", "--help"}); err != nil {
			t.Fatalf("top --help returned error: %v", err)
		}
	})
	for _, want := range []string{
		"blend style: toggle Now, Extender, Internals, Events, Resources popups",
		"split style: start a UDP and IPv6 capability scan on the selected provider",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("top --help missing %q:\n%s", want, out)
		}
	}
}

