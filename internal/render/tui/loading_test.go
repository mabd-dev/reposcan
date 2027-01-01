package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestLoadingView_FitsTerminal(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {10, 3}, {40, 10}, {80, 24}, {200, 60}} {
		m := startupModel(t, "/root/"+strings.Repeat("dir/", 40))
		m.width, m.height = size[0], size[1]
		view := m.loadingView()
		if w, h := lipgloss.Width(view), lipgloss.Height(view); w > size[0] || h > size[1] {
			t.Errorf("view is %dx%d, does not fit %v", w, h, size)
		}
	}
}

func TestLoadingSpinner_RunsOnlyWhileLoading(t *testing.T) {
	m := startupModel(t, t.TempDir())
	before := m.View().Content

	m, cmd := update(t, m, m.spinner.Tick())
	if cmd == nil || m.View().Content == before {
		t.Fatal("a tick must advance the spinner and schedule the next one")
	}

	// A refresh can start while a tick of the previous load is still pending.
	// Only one of the two may continue, or the spinner speeds up.
	pending, started := m.spinner.Tick(), m.spinner.Tick()
	m, first := update(t, m, pending)
	m, second := update(t, m, started)
	if first == nil || second != nil {
		t.Errorf("continued ticks = %v, %v; want only the first", first != nil, second != nil)
	}

	m, _ = update(t, m, generateReportResponse{report: sampleScanReport()})
	if _, cmd := update(t, m, m.spinner.Tick()); cmd != nil {
		t.Error("ticks must stop once loaded")
	}
}

func TestLoadingView_EscapesRoots(t *testing.T) {
	m := startupModel(t, "/tmp/plain")
	wantHeight := lipgloss.Height(strings.TrimSpace(m.loadingView()))

	m.configs.Roots = []string{"/tmp/new\nline", "/tmp/esc\x1b[2J"}
	view := m.loadingView()
	if want := `/tmp/new\nline, /tmp/esc\x1b[2J`; !strings.Contains(view, want) {
		t.Errorf("view does not show %q:\n%q", want, view)
	}
	if got := lipgloss.Height(strings.TrimSpace(view)); got != wantHeight {
		t.Errorf("content is %d rows, want %d", got, wantHeight)
	}
}
