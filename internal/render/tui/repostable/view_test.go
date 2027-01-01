package repostable

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mabd-dev/reposcan/internal/theme"
	"github.com/mabd-dev/reposcan/pkg/report"
)

// stubTheme returns a minimal theme sufficient for view tests.
func stubTheme() theme.Theme {
	colors := theme.ColorScheme{
		Foreground:   lipgloss.Color("#ffffff"),
		Accent:       lipgloss.Color("#00ff00"),
		Border:       lipgloss.Color("#444444"),
		BorderActive: lipgloss.Color("#00ff00"),
	}
	styles := theme.Styles{
		Base:  lipgloss.NewStyle(),
		Muted: lipgloss.NewStyle(),
		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colors.BorderActive),
		BoxMuted: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colors.Border),
		TableHeader:      lipgloss.NewStyle(),
		TableRow:         lipgloss.NewStyle(),
		TableSelectedRow: lipgloss.NewStyle(),
	}
	return theme.Theme{Colors: colors, Styles: styles}
}

func TestView_EmptyState_FilterNoMatches(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates: []report.RepoState{
				{Repo: "alpha", Branch: "main", ID: "alpha"},
				{Repo: "beta", Branch: "main", ID: "beta"},
			},
			TotalScannedRepos: 2,
		},
		80,
		20,
		Options{},
	)

	// Apply a text filter that matches nothing.
	m.Filter("zzzz")

	view := m.View()

	if !strings.Contains(view, "No repositories match your search") {
		t.Errorf("expected 'no match' message when filter returns empty, got:\n%s", view)
	}

	if !strings.Contains(view, "🔎") {
		t.Errorf("expected search emoji, got:\n%s", view)
	}

	// Make sure we do NOT show the misleading 'all clean' message.
	if strings.Contains(view, "spotless") {
		t.Errorf("expected NO 'spotless' message when filter is active, got:\n%s", view)
	}
}

func TestView_EmptyState_NoReposFound(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 0,
		},
		80,
		20,
		Options{},
	)

	view := m.View()

	if !strings.Contains(view, "No repositories found in the scanned directory") {
		t.Errorf("expected 'no repos found' message, got:\n%s", view)
	}

	if !strings.Contains(view, "🔍") {
		t.Errorf("expected magnifying-glass emoji, got:\n%s", view)
	}
}

func TestView_EmptyState_AllClean(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 3, // 3 repos found but all clean / filtered out
		},
		80,
		20,
		Options{},
	)

	view := m.View()

	if !strings.Contains(view, "All repositories are clean") {
		t.Errorf("expected 'all clean' message, got:\n%s", view)
	}

	if !strings.Contains(view, "✨") {
		t.Errorf("expected sparkle emoji, got:\n%s", view)
	}
}

func TestView_EmptyState_NoTablePlaceholder(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 0,
		},
		80,
		20,
		Options{},
	)

	view := m.View()

	// The old code used to inject an empty table row {{"", "", ""}}.
	// With the fix, the table should not appear at all.
	if strings.Contains(view, "Repo") && strings.Contains(view, "Branch") && strings.Contains(view, "State") {
		t.Errorf("expected NO table headers in empty state, got:\n%s", view)
	}
}

func TestView_WithRepos_RendersTable(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates: []report.RepoState{
				{Repo: "foo", Branch: "main", ID: "foo"},
			},
			TotalScannedRepos: 1,
		},
		80,
		20,
		Options{},
	)

	view := m.View()

	if !strings.Contains(view, "foo") {
		t.Errorf("expected repo name 'foo' in table view, got:\n%s", view)
	}

	if !strings.Contains(view, "Repo") {
		t.Errorf("expected table header 'Repo' in table view, got:\n%s", view)
	}
}

func TestView_CheckoutHighlightSpansWholeRow(t *testing.T) {
	th := stubTheme()
	th.Colors.Muted = lipgloss.Color("#777777")
	th.Styles.TableSelectedRow = lipgloss.NewStyle().
		Foreground(th.Colors.Accent).Background(lipgloss.Color("#123456")).Bold(true)
	r := report.ScanReport{RepoStates: []report.RepoState{
		{Repo: "up", Path: "first", Branch: "main"},
		{Repo: "up", Path: "second", Branch: "next"},
	}}
	const width = 122 // Column percentages don't divide evenly.
	m := New(th, r, width, 10, Options{ShowVCS: true})

	check := func(selected, other string) {
		t.Helper()
		view := m.tbl.View()
		muted := ansi.NewStyle().ForegroundColor(th.Colors.Muted).String() + "(up)"
		if !strings.Contains(view, other+" "+muted+ansi.ResetStyle) {
			t.Errorf("unselected checkout lost its muted label: %q", view)
		}
		// The first full reset must be at the right edge, not after the repo name.
		start := strings.TrimSuffix(th.Styles.TableSelectedRow.Render(selected+" "), ansi.ResetStyle)
		_, rest, ok := strings.Cut(view, start)
		highlighted, _, reset := strings.Cut(rest, ansi.ResetStyle)
		accent := ansi.NewStyle().ForegroundColor(th.Colors.Accent).String()
		if !ok || !reset || !strings.HasPrefix(highlighted, muted+accent) || lipgloss.Width(start+highlighted) != width {
			t.Errorf("expected full-width highlight for %s: %q", selected, view)
		}
	}
	check("first", "second")
	m.tbl.SetCursor(1)
	th.Colors.Muted = lipgloss.Color("#999999")
	th.Colors.Accent = lipgloss.Color("#00ffff")
	th.Styles.TableSelectedRow = th.Styles.TableSelectedRow.Foreground(th.Colors.Accent)
	m.UpdateTheme(th)
	check("second", "first")
}

func TestUpdate_EmptyState_DoesNotCrash(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 0,
		},
		80,
		20,
		Options{},
	)

	// Simulate a keypress when there are no repos — should not panic.
	keyMsg := tea.KeyPressMsg{Text: "j"}
	_, cmd := m.Update(keyMsg)
	if cmd != nil {
		t.Error("expected nil command for empty-state key update")
	}
}

func TestUpdate_EmptyState_WindowSize_PassesThrough(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 0,
		},
		80,
		20,
		Options{},
	)

	// Window-size messages should still reach the underlying table.
	wsMsg := tea.WindowSizeMsg{Width: 100, Height: 30}
	_, cmd := m.Update(wsMsg)
	if cmd != nil {
		t.Error("expected nil command for window-size in empty state")
	}
}

func TestReposCount_Empty_ReturnsZero(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 0,
		},
		80,
		20,
		Options{},
	)

	if m.ReposCount() != 0 {
		t.Errorf("expected 0 repos, got %d", m.ReposCount())
	}
}

func TestReposCount_NonEmpty_ReturnsCount(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates: []report.RepoState{
				{Repo: "a", ID: "a"},
				{Repo: "b", ID: "b"},
			},
			TotalScannedRepos: 2,
		},
		80,
		20,
		Options{},
	)

	if m.ReposCount() != 2 {
		t.Errorf("expected 2 repos, got %d", m.ReposCount())
	}
}

func TestSetReport_UpdatesTotalRepos(t *testing.T) {
	m := New(
		stubTheme(),
		report.ScanReport{
			RepoStates:        []report.RepoState{},
			TotalScannedRepos: 0,
		},
		80,
		20,
		Options{},
	)

	m.SetReport(report.ScanReport{
		RepoStates: []report.RepoState{
			{Repo: "x", ID: "x"},
		},
		TotalScannedRepos: 5,
	})

	if m.report.TotalScannedRepos != 5 {
		t.Errorf("expected totalRepos=5 after SetReport, got %d", m.report.TotalScannedRepos)
	}
}

func TestUpdate_WrapsAtTableBoundaries(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	m.tbl.SetCursor(1)

	m, cmd := m.Update(tea.KeyPressMsg{Text: "j"})
	if m.Cursor() != 0 || cmd != nil {
		t.Fatalf("j from last row: cursor = %d, cmd = %v; want cursor 0 and nil command", m.Cursor(), cmd)
	}

	m, cmd = m.Update(tea.KeyPressMsg{Text: "k"})
	if m.Cursor() != 1 || cmd != nil {
		t.Fatalf("k from first row: cursor = %d, cmd = %v; want cursor 1 and nil command", m.Cursor(), cmd)
	}
}

func TestUpdate_DelegatesNavigation(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})

	m, _ = m.Update(tea.KeyPressMsg{Text: "j"})
	if m.Cursor() != 1 {
		t.Fatalf("j from first row moved cursor to %d, want 1", m.Cursor())
	}

	m, _ = m.Update(tea.KeyPressMsg{Text: "k"})
	if m.Cursor() != 0 {
		t.Fatalf("k from last row moved cursor to %d, want 0", m.Cursor())
	}
}
