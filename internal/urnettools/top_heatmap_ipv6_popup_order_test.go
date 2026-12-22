package urnettools

import (
	"slices"
	"testing"

	"github.com/urnetwork/connect"
	"github.com/urnetwork/connect/internal/tui"
)

// On the IPv6 layer a grouped popup orders by IPv6 class first and health
// severity only inside the same class, matching the uncached path and heading.
func TestIPv6GroupedPopupOrder(t *testing.T) {
	m := topHeatGridModel(t, tui.DefaultTheme(), 4)
	m.proxyHeatmapStyle = heatmapAurora
	m.proxyHeatmapIPv6 = true
	m.proxyHeatmapHits = map[proxyHeatmapPoint][]int{{x: 0, y: 0}: {1, 2, 3, 4}}
	m.proxyCells = []proxyCell{
		{index: 1, state: connect.ProxyCellUp},
		{index: 2, state: connect.ProxyCellUp},
		{index: 3, state: connect.ProxyCellDead},
		{index: 4, state: connect.ProxyCellDegraded},
	}
	m.proxyDetail = map[int]ProxyCellDetail{
		1: {Index: 1, IPv6: "yes", IPv6UDP: "yes"},
		2: {Index: 2, IPv6: "no"},
		3: {Index: 3, IPv6: "yes", IPv6UDP: "yes"},
		4: {Index: 4, IPv6: "no"},
	}
	got := m.proxyCellAt(0, 0)
	want := []int{1, 4, 2, 3}
	if !slices.Equal(got, want) {
		t.Fatalf("IPv6 grouped popup order = %v, want IPv6 class first with health severity as tie-breaker %v", got, want)
	}
}
