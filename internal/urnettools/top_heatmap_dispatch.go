package urnettools

import "github.com/urnetwork/connect/internal/tui"

// drawProxyHeatmap selects the heatmap renderer for the Proxies panel.
func (m *topModel) drawProxyHeatmap(b *tui.Buffer) {
	m.proxyHeatmapHits = nil
	// A running scan draws the Sonar scan view instead of the chosen style.
	// This is render-only: the operator's saved style is untouched.
	if m.snap != nil && m.snap.Proxies.Scan != nil && m.snap.Proxies.Scan.Running {
		m.drawSonar(b, m.snap.Proxies.Scan)
		return
	}
	switch m.proxyHeatmapStyle {
	case heatmapAurora:
		m.drawProxyAurora(b)
		return
	case heatmapSonar:
		m.drawProxySonar(b)
		return
	case heatmapLocality:
		m.drawProxyLocality(b)
		return
	case heatmapBlocks:
		m.drawProxyBlocks(b)
		return
	case heatmapTimeline:
		m.drawProxyTimeline(b)
		return
	}
	m.drawProxyGrid(b)
}
