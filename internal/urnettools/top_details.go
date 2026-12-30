package urnettools

import (
	"fmt"

	"github.com/urnetwork/connect/internal/tui"
)

// drawDetails shows the selected diagnostics or side-box popup without
// changing the underlying panel layout.
func (m *topModel) drawDetails(b *tui.Buffer) {
	w, h := min(b.Width(), 76), min(b.Height(), 18)
	switch m.panel {
	case "goroutines":
		w, h = min(b.Width(), 100), min(b.Height(), 30)
	case "now":
		w, h = min(b.Width(), 78), min(b.Height(), 32)
	case "extender":
		w, h = min(b.Width(), 82), min(b.Height(), 30)
	case "internals":
		w, h = min(b.Width(), 82), min(b.Height(), 24)
	case "events":
		w, h = min(b.Width(), 90), min(b.Height(), 24)
	case "resources":
		w, h = min(b.Width(), 78), min(b.Height(), 16)
	}
	if w < 4 || h < 4 {
		return
	}
	r := tui.Rect{X: (b.Width() - w) / 2, Y: (b.Height() - h) / 2, W: w, H: h}
	title := map[string]string{
		"alerts":     "Alerts",
		"gauges":     "Resource gauges",
		"carriers":   "Extender carriers",
		"goroutines": "Goroutines",
		"now":        "Now",
		"extender":   "Extender",
		"internals":  "Internals",
		"events":     "Events",
		"resources":  "Resources",
	}[m.panel]
	if m.panel == "now" && m.snap != nil && m.snap.H3Mode != "" && m.snap.H3Mode != "direct" {
		title += "  h3:" + m.snap.H3Mode
	}
	if m.panel == "internals" && m.rt.showing {
		title = "Goroutines"
	}

	in := tui.DrawBox(b.Sub(r), title, m.theme.Frame, m.theme.Border, m.theme.Accent, m.theme.ASCII)
	in.Fill(in.Rect(), ' ', tui.Style{})
	if in.Height() < 2 {
		return
	}
	content := in.Sub(tui.Rect{W: in.Width(), H: in.Height() - 1})
	closeHint := "Esc closes"
	switch m.panel {
	case "alerts":
		if m.alertRows() == 0 {
			content.Put("No active alerts", 0, 0, m.theme.Dim)
		} else {
			m.drawAlertBanner(content)
		}
	case "gauges":
		m.drawGauges(content)
	case "carriers":
		m.drawCarriers(content)
	case "goroutines":
		m.drawGoroutineGroups(content)
	case "now":
		closeHint = "N or Esc closes"
		m.drawNowPopup(content)
	case "extender":
		closeHint = m.drawExtenderPopup(content)
	case "internals":
		closeHint = "I or Esc closes"
		m.drawInternals(content)
	case "events":
		closeHint = "E or Esc closes"
		m.drawEvents(content)
	case "resources":
		closeHint = "S or Esc closes"
		m.drawResources(content)
	}
	in.Put(tui.Truncate(closeHint, in.Width(), m.theme.ASCII), 0, in.Height()-1, m.theme.Dim)
}

// drawNowPopup renders the Now box inside a popup with every optional section
// enabled when data is present. The state reason and restart row are kept
// first; optional sections yield rows, lowest priority first, until the content
// fits the popup height.
func (m *topModel) drawNowPopup(content *tui.Buffer) {
	prevPeaks := m.showPeaks
	prevFamily := m.showFamilyRates
	prevLifetime := m.showLifetimeTraffic
	prevHideBytes := m.hideNowBytes
	prevUnique := m.uniqueClientRows
	prevEncryption := m.showEncryption
	defer func() {
		m.showPeaks = prevPeaks
		m.showFamilyRates = prevFamily
		m.showLifetimeTraffic = prevLifetime
		m.hideNowBytes = prevHideBytes
		m.uniqueClientRows = prevUnique
		m.showEncryption = prevEncryption
	}()

	encRows := 0
	if m.snap != nil {
		encRows = len(encryptionPopupLines(m.snap, content.Width(), m.theme.ASCII))
	}
	m.showEncryption = encRows > 0
	m.hideNowBytes = false
	m.showLifetimeTraffic = m.hasTraffic()
	_, _, _, _, haveFamily := m.familyRates()
	m.showFamilyRates = m.hasTraffic() && haveFamily
	m.showPeaks = m.hasTraffic() && m.peaks.watching()
	if m.snap != nil && m.snap.UniqueClients != nil {
		m.uniqueClientRows = 2
	} else {
		m.uniqueClientRows = 0
	}
	for m.nowPopupRows(content.Width()) > content.Height() {
		switch {
		case m.showPeaks:
			m.showPeaks = false
		case m.showEncryption:
			// The sessions row already carries these counts, so the table
			// gives way before any figure that has no other place.
			m.showEncryption = false
		case m.uniqueClientRows > 1:
			m.uniqueClientRows--
		case m.showFamilyRates:
			m.showFamilyRates = false
		case m.uniqueClientRows > 0:
			m.uniqueClientRows--
		case m.hasTraffic() && !m.hideNowBytes:
			m.hideNowBytes = true
		default:
			m.drawNow(content)
			return
		}
	}
	m.drawNow(content)
}

// nowPopupRows counts the rows drawNow paints with the current optional
// toggles, including the wrapped state reason.
func (m *topModel) nowPopupRows(width int) int {
	s := m.snap
	if s == nil {
		return 1
	}
	rows := 3 // RATE header and two rate rows, or current, 1m and 5m
	if s.Traffic != nil {
		if m.showFamilyRates {
			if _, _, _, _, have := m.familyRates(); have {
				rows++
			}
		}
		if !m.hideNowBytes {
			rows += 5
		}
		if m.showPeaks {
			rows += topPeakRows
		}
	}
	rows++ // clients
	if s.UniqueClients != nil {
		rows += m.uniqueClientRows
	}
	rows += 2 // sessions and pressure
	if m.showEncryption {
		rows += len(encryptionPopupLines(s, width, m.theme.ASCII))
	}
	rows++ // restart row, always reserved
	if _, text, ok := s.whyRow(); ok {
		rows += len(wrapText(text, width, 2, m.theme.ASCII))
	}
	return rows
}

// drawExtenderPopup renders every row from extenderBoxRowsForHeight with
// scrolling so no port, family state, probe state, DOWN warning or carrier
// ipv4/ipv6 row is ever dropped.
func (m *topModel) drawExtenderPopup(content *tui.Buffer) string {
	th := m.theme
	rows := extenderBoxRowsForHeight(m.extender, m.now(), th.ASCII, -1)
	if len(rows) == 0 {
		content.Put("no data", 0, 0, th.Dim)
		return "X or Esc closes"
	}
	// A long value continues on the next line, so nothing is cut.
	type line struct {
		col        int
		key, value string
		level      topLevel
	}
	var lines []line
	for _, row := range rows {
		col := 10
		if len(row.key) >= col {
			col = len(row.key) + 1
		}
		for i, part := range wrapFull(row.value, content.Width()-col) {
			key := ""
			if i == 0 {
				key = row.key
			}
			lines = append(lines, line{col, key, part, row.level})
		}
	}
	maxScroll := max(0, len(lines)-content.Height())
	m.panelScroll = min(max(m.panelScroll, 0), maxScroll)
	start := m.panelScroll
	for i := start; i < len(lines) && i-start < content.Height(); i++ {
		l := lines[i]
		content.Put(l.key, 0, i-start, th.Dim)
		content.Put(l.value, l.col, i-start, m.style(l.level))
	}
	if maxScroll > 0 {
		return fmt.Sprintf("X or Esc closes   Up/Down scroll (%d-%d/%d)", start+1, min(len(lines), start+content.Height()), len(lines))
	}
	return "X or Esc closes"
}

// togglePanel opens the named popup, or closes it when it is already open.
func (m *topModel) togglePanel(name string) {
	if m.panel == name {
		if m.panel == "goroutines" {
			m.rt.showing = false
		}
		m.panel = ""
		m.panelScroll = 0
		return
	}
	m.panel = name
	m.panelScroll = 0
}

// scrollPopup moves the active popup's scroll offset by delta rows.
func (m *topModel) scrollPopup(delta int) {
	switch m.panel {
	case "events":
		m.scrollEvents(delta)
	case "goroutines":
		m.scrollGoroutines(delta)
	case "internals":
		if m.rt.showing {
			m.scrollGoroutines(delta)
		} else {
			m.panelScroll = max(0, m.panelScroll+delta)
		}
	default:
		m.panelScroll = max(0, m.panelScroll+delta)
	}
}

func (m *topModel) scrollGoroutines(delta int) {
	if m.rt.groups == nil {
		return
	}
	maxOff := max(0, len(m.rt.groups.Groups)-m.gorHeight)
	m.gorScroll = min(max(0, m.gorScroll+delta), maxOff)
}
