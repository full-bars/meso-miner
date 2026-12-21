package urnettools

import (
	"strings"
	"testing"

	"github.com/urnetwork/connect/internal/tui"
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

// The ? overlay is style-aware for S: split starts the capability scan and
// blend opens the Resources popup and points at the menu scan row.
func TestTopHelpOverlaySScanIsStyleAware(t *testing.T) {
	clock := &fakeClock{t: topBase}
	m := newTestModel(tui.DefaultTheme(), topProviders(1), clock)
	m.apply(0, blendTestSnapshot(true), nil)
	m.help = true
	split, _ := showOnSim(t, m, 120, 40)
	if !strings.Contains(split, "start a UDP and IPv6 capability scan") {
		t.Fatalf("split help missing the S capability scan:\n%s", split)
	}
	m.viewStyle = topStyleBlend
	blend, _ := showOnSim(t, m, 120, 40)
	if !strings.Contains(blend, "toggle the Resources popup (capability scan: m menu)") {
		t.Fatalf("blend help missing the S Resources popup and scan hint:\n%s", blend)
	}
	if strings.Contains(blend, "S                start a UDP") {
		t.Fatalf("blend help still claims S starts the scan:\n%s", blend)
	}
}
