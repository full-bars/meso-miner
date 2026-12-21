package urnettools

import (
	"strings"
	"testing"

	"github.com/urnetwork/connect/internal/tui"
)

func TestTopNowLifetimeTotals(t *testing.T) {
	const gib = 1 << 30
	for _, tc := range []struct {
		name          string
		billed, moved *uint64
		want          []string
		absent        []string
	}{
		{"both", u64ptr(300 * gib), u64ptr(500 * gib), []string{"billable     45G     300G", "moved        90G     500G"}, nil},
		{"older provider", nil, nil, []string{"billable     45G        -", "moved        90G        -"}, nil},
		{"zero billed only", u64ptr(0), nil, []string{"billable     45G       0B"}, []string{"500G"}},
		{"moved only", nil, u64ptr(500 * gib), []string{"moved        90G     500G"}, []string{"300G"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
			snap := topFlowing(t)
			snap.Traffic.LifetimeBillableBytes = tc.billed
			snap.Traffic.LifetimeTotalBytes = tc.moved
			m.apply(0, snap, nil)
			got, _ := showOnSim(t, m, 100, 30)
			for _, s := range tc.want {
				if !strings.Contains(got, s) {
					t.Errorf("missing %q:\n%s", s, got)
				}
			}
			for _, s := range tc.absent {
				if strings.Contains(got, s) {
					t.Errorf("unexpected %q:\n%s", s, got)
				}
			}
		})
	}
}

func TestTopLifetimeTotalsKeepResourcesOnShortScreen(t *testing.T) {
	m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
	snap := topFlowing(t)
	snap.Traffic.LifetimeBillableBytes = u64ptr(300 << 30)
	snap.Traffic.LifetimeTotalBytes = u64ptr(500 << 30)
	snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
	snap.Resources.Goroutines = 0 // three Resources rows leave room for uniq
	m.apply(0, snap, nil)
	got, _ := showOnSim(t, m, 80, 24)
	for _, want := range []string{"uniq      134 (7/22)", "Resources", "heap", "fds", "rss"} {
		if !strings.Contains(got, want) {
			t.Errorf("80x24 missing %q:\n%s", want, got)
		}
	}

	// With RestartPending active at 80x24, Resources must still stay unclipped.
	snap.RestartPending = true
	m.apply(0, snap, nil)
	got, _ = showOnSim(t, m, 80, 24)
	for _, want := range []string{"RESTART PENDING", "Resources", "heap", "fds", "rss"} {
		if !strings.Contains(got, want) {
			t.Errorf("80x24 restart-pending missing %q:\n%s", want, got)
		}
	}

	// At 100x30 both full unique client rows and all Resources rows fit.
	snap.RestartPending = false
	m.apply(0, snap, nil)
	got, _ = showOnSim(t, m, 100, 30)
	for _, want := range []string{"uniq      134 (7/22)", "Resources", "heap", "fds", "rss"} {
		if !strings.Contains(got, want) {
			t.Errorf("100x30 missing %q:\n%s", want, got)
		}
	}
}

func TestTopUniqueClients(t *testing.T) {
	m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
	snap := topFlowing(t)
	snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
	m.apply(0, snap, nil)
	got, _ := showOnSim(t, m, 120, 40)
	for _, want := range []string{"uniq      134 (7/22)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
}

func TestTopNowStateReasonVisibleWithLifetimeAndUniqueClients(t *testing.T) {
	reason := "all proxies down"
	t.Run("short 80x24 with traffic lifetime and reason", func(t *testing.T) {
		m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
		snap := topFlowing(t)
		snap.State = "degraded"
		snap.StateReason = &reason
		snap.Traffic.LifetimeBillableBytes = u64ptr(300 << 30)
		snap.Traffic.LifetimeTotalBytes = u64ptr(500 << 30)
		m.apply(0, snap, nil)
		got, _ := showOnSim(t, m, 80, 24)
		for _, want := range []string{reason, "Resources", "heap", "fds", "rss"} {
			if !strings.Contains(got, want) {
				t.Errorf("80x24 missing %q:\n%s", want, got)
			}
		}
	})

	t.Run("23-row side column with lifetime unique clients and reason", func(t *testing.T) {
		m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
		snap := topFlowing(t)
		snap.State = "degraded"
		snap.StateReason = &reason
		snap.Traffic.LifetimeBillableBytes = u64ptr(300 << 30)
		snap.Traffic.LifetimeTotalBytes = u64ptr(500 << 30)
		snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
		m.apply(0, snap, nil)
		got, _ := showOnSim(t, m, 100, 26)
		for _, want := range []string{reason, "Resources", "heap", "fds", "rss"} {
			if !strings.Contains(got, want) {
				t.Errorf("100x26 missing %q:\n%s", want, got)
			}
		}
	})

	t.Run("no traffic with unique clients and reason", func(t *testing.T) {
		m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
		snap := topFlowing(t)
		snap.Traffic = nil
		snap.State = "degraded"
		snap.StateReason = &reason
		snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
		m.apply(0, snap, nil)
		got, _ := showOnSim(t, m, 80, 24)
		for _, want := range []string{"uniq all  134", "1h / 24h  7 / 22", reason, "Resources", "heap", "fds", "rss"} {
			if !strings.Contains(got, want) {
				t.Errorf("80x24 no-traffic missing %q:\n%s", want, got)
			}
		}
		gotShort, _ := showOnSim(t, m, 80, 20)
		if !strings.Contains(gotShort, reason) {
			t.Errorf("80x20 no-traffic missing %q:\n%s", reason, gotShort)
		}
	})

	t.Run("tall 100x30 fits lifetime unique clients and reason", func(t *testing.T) {
		m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
		snap := topFlowing(t)
		snap.State = "degraded"
		snap.StateReason = &reason
		snap.Traffic.LifetimeBillableBytes = u64ptr(300 << 30)
		snap.Traffic.LifetimeTotalBytes = u64ptr(500 << 30)
		snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
		m.apply(0, snap, nil)
		got, _ := showOnSim(t, m, 100, 30)
		for _, want := range []string{"uniq      134 (7/22)", reason, "Resources", "heap", "fds", "rss"} {
			if !strings.Contains(got, want) {
				t.Errorf("100x30 missing %q:\n%s", want, got)
			}
		}
	})
}

func TestTopFourResourceRowsFitAt80x24(t *testing.T) {
	short := "all proxies down"
	long := "all proxies down and no route answered"
	for _, tc := range []struct {
		name    string
		reason  string
		restart bool
		want    []string
		absent  []string
	}{
		{"lifetime totals", "", false, []string{"RATE", "clients", "gor   42"}, []string{"BYTES", " lifetime "}},
		{"restart pending", "", true, []string{"RESTART PENDING", "gor   42"}, nil},
		{"one line reason", short, false, []string{short, "gor   42"}, nil},
		// Too much for one screen: the Now panel keeps the whole reason.
		{"two line reason", long, true, []string{"RESTART PENDING", "route answered", "heap", "fds", "rss"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(tui.DefaultTheme(), topProviders(1), &fakeClock{t: topBase})
			snap := topFlowing(t)
			snap.Resources.Goroutines = 42
			snap.RestartPending = tc.restart
			if tc.reason != "" {
				snap.State = "degraded"
				snap.StateReason = &tc.reason
			}
			snap.Traffic.LifetimeBillableBytes = u64ptr(300 << 30)
			snap.Traffic.LifetimeTotalBytes = u64ptr(500 << 30)
			snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
			m.apply(0, snap, nil)
			got, _ := showOnSim(t, m, 80, 24)
			for _, want := range append(tc.want, "pressure") {
				if !strings.Contains(got, want) {
					t.Errorf("80x24 missing %q:\n%s", want, got)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(got, absent) {
					t.Errorf("80x24 unexpected %q:\n%s", absent, got)
				}
			}
		})
	}
}

// The Now popup reserves rows for the state reason before optional rows. At
// 80x20 the peaks block yields so a degraded node's reason stays visible; at a
// tall size every section is still shown.
func TestTopNowPopupKeepsStateReasonAtShortHeight(t *testing.T) {
	clock := &fakeClock{t: topBase}
	build := func() *topModel {
		snap, lt := topFlowingWithFamily(t)
		reason := "no route"
		snap.State = "degraded"
		snap.StateReason = &reason
		snap.Traffic.LifetimeBillableBytes = u64ptr(300 << 30)
		snap.Traffic.LifetimeTotalBytes = u64ptr(500 << 30)
		snap.UniqueClients = &SnapshotUniqueClients{Lifetime: 134, Hour: 7, Day: 22}
		m := newTestModel(tui.DefaultTheme(), topProviders(1), clock)
		m.apply(0, snap, nil)
		m.applyTraffic(0, lt, nil)
		m.peaks.observeLive(topBase, 1e6, 2e6)
		m.panel = "now"
		return m
	}
	got, _ := showOnSim(t, build(), 80, 20)
	for _, want := range []string{"no route", "lifetime", "uniq all", "family   v4"} {
		if !strings.Contains(got, want) {
			t.Errorf("80x20 Now popup missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "peak/s") {
		t.Errorf("80x20 Now popup drew peaks instead of reserving the reason:\n%s", got)
	}
	tall, _ := showOnSim(t, build(), 100, 30)
	for _, want := range []string{"no route", "lifetime", "uniq all", "family   v4", "peak/s"} {
		if !strings.Contains(tall, want) {
			t.Errorf("100x30 Now popup missing %q:\n%s", want, tall)
		}
	}
}
