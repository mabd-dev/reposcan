package repostable

import (
	"path/filepath"
	"reflect"
	"testing"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/mabd-dev/reposcan/pkg/report"
)

func testReport() report.ScanReport {
	return report.ScanReport{
		RepoStates: []report.RepoState{
			{ID: "alpha", Repo: "Alpha", Branch: "main"},
			{ID: "beta", Repo: "Beta", Branch: "Feature/One"},
		},
		TotalScannedRepos: 2,
	}
}

func TestUpdateWindowSizeResizesTableAndColumns(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{ShowVCS: true})

	got := m.UpdateWindowSize(102, 32)

	if got.width != 100 || got.height != 30 {
		t.Fatalf("model size = %dx%d, want 100x30", got.width, got.height)
	}
	if got.tbl.Width() != 100 || got.tbl.Height() != 29 {
		t.Fatalf("table viewport size = %dx%d, want 100x29", got.tbl.Width(), got.tbl.Height())
	}
	wantColumns := createColumns(100, Options{ShowVCS: true})
	if !reflect.DeepEqual(got.tbl.Columns(), wantColumns) {
		t.Fatalf("columns = %#v, want %#v", got.tbl.Columns(), wantColumns)
	}
}

func TestFilterMatchesRepoAndBranchIgnoringCaseAndWhitespace(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  string
	}{
		{name: "repo", query: "  ALP  ", want: "alpha"},
		{name: "branch", query: "feature", want: "beta"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := New(stubTheme(), testReport(), 80, 20, Options{})
			m.Filter(tc.query)

			if m.ReposCount() != 1 || m.filteredRepos[0].ID != tc.want {
				t.Fatalf("filtered repos = %#v, want only %q", m.filteredRepos, tc.want)
			}
			if m.filterQuery != tc.query {
				t.Fatalf("filterQuery = %q, want original query %q", m.filterQuery, tc.query)
			}
		})
	}
}

func TestCheckoutsOfSameRemote(t *testing.T) {
	r := report.ScanReport{RepoStates: []report.RepoState{
		{ID: "a", Repo: "up", Path: filepath.Join("work", "g-ahead"), Branch: "main"},
		{ID: "b", Repo: "up", Path: filepath.Join("home", "g-behind"), Branch: "main"},
	}}
	th := stubTheme()
	th.Colors.Muted = lipgloss.Color("#777777")
	m := New(th, r, 80, 20, Options{})
	mutedRepo := lipgloss.NewStyle().Foreground(th.Colors.Muted).Render("(up)")
	for i, want := range []string{"g-ahead " + mutedRepo, "g-behind " + mutedRepo} {
		if got := m.tbl.Rows()[i][0]; got != want {
			t.Errorf("Repo cell %d = %q, want %q", i, got, want)
		}
	}

	for _, query := range []string{"  G-BEHIND ", "home", filepath.Join("home", "g-behind")} {
		m.Filter(query)
		if m.ReposCount() != 1 || m.GetCurrentRepoState().ID != "b" {
			t.Errorf("filter %q returned %#v, want only b", query, m.filteredRepos)
		}
	}
	m.Filter("up")
	if m.ReposCount() != 2 || m.GetCurrentRepoState().Repo != "up" {
		t.Errorf("filter by remote name returned %#v, want both checkouts", m.filteredRepos)
	}
}

func TestRepoCellWithoutDistinctNames(t *testing.T) {
	rows := createRows([]report.RepoState{
		{Repo: "up", Path: filepath.Join("work", "up")},
		{Repo: "up"},
		{Path: filepath.Join("work", "local")},
		{Repo: "up", Path: "."},
	}, stubTheme(), Options{})
	for i, want := range []string{"up", "up", "local", "up"} {
		if got := rows[i][0]; got != want {
			t.Errorf("Repo cell %d = %q, want %q", i, got, want)
		}
	}
}

func TestFilterPreservesValidCursorAndResetsInvalidCursor(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	m.tbl.SetCursor(1)

	m.Filter("")
	if m.Cursor() != 1 {
		t.Fatalf("cursor after unfiltered refresh = %d, want 1", m.Cursor())
	}

	m.Filter("Alpha")
	if m.Cursor() != 0 {
		t.Fatalf("cursor after result set shrinks = %d, want 0", m.Cursor())
	}
}

func TestSetReportReappliesCurrentFilter(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	m.Filter("feature")

	m.SetReport(report.ScanReport{
		RepoStates: []report.RepoState{
			{ID: "gamma", Repo: "Gamma", Branch: "feature/two"},
			{ID: "delta", Repo: "Delta", Branch: "main"},
		},
		TotalScannedRepos: 2,
	})

	if m.ReposCount() != 1 || m.filteredRepos[0].ID != "gamma" {
		t.Fatalf("filtered repos = %#v, want updated matching repo", m.filteredRepos)
	}
}

func TestUpdateRepoStateUpdatesFilteredAndOriginalReports(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	updated := report.RepoState{ID: "beta", Repo: "Beta", Branch: "updated"}

	m.UpdateRepoState(1, updated)

	if got := m.filteredRepos[1]; !reflect.DeepEqual(got, updated) {
		t.Fatalf("filtered state = %#v, want %#v", got, updated)
	}
	if got := m.report.RepoStates[1]; !reflect.DeepEqual(got, updated) {
		t.Fatalf("report state = %#v, want %#v", got, updated)
	}
	if got := m.tbl.Rows()[0][0]; got != "Alpha" {
		t.Fatalf("unchanged row repo = %q, want Alpha", got)
	}
	if got := m.tbl.Rows()[1][1]; got != "updated" {
		t.Fatalf("rendered branch = %q, want updated", got)
	}
}

func TestUpdateRepoStatePersistsFilteredRepoUpdate(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	m.Filter("Beta")
	updated := report.RepoState{ID: "beta", Repo: "Beta", Branch: "updated"}

	m.UpdateRepoState(0, updated)

	if got := m.report.RepoStates[1]; !reflect.DeepEqual(got, updated) {
		t.Fatalf("report state = %#v, want %#v", got, updated)
	}

	m.Filter("")
	if got := m.filteredRepos[1]; !reflect.DeepEqual(got, updated) {
		t.Fatalf("state after clearing filter = %#v, want %#v", got, updated)
	}
	if got := m.tbl.Rows()[1][1]; got != "updated" {
		t.Fatalf("rendered branch after clearing filter = %q, want updated", got)
	}
}

func TestUpdateRepoStateIgnoresUpdatesWithoutMatchingRepo(t *testing.T) {
	tests := []struct {
		name  string
		index int
		state report.RepoState
		// prepare runs after the "Beta" filter is applied, before the update.
		prepare func(m *Model)
	}{
		{
			name:  "index below range",
			index: -1,
			state: report.RepoState{ID: "beta", Repo: "Beta", Branch: "updated"},
		},
		{
			// Index 1 exists in the report but not in the filtered rows.
			name:  "index past filtered rows",
			index: 1,
			state: report.RepoState{ID: "beta", Repo: "Beta", Branch: "updated"},
		},
		{
			name:  "ID differs from filtered row",
			index: 0,
			state: report.RepoState{ID: "unknown", Repo: "Unknown"},
		},
		{
			// A refresh for alpha that was started at row 0 before the filter
			// changed must not overwrite beta, which is now at row 0.
			name:  "ID of another repo in the report",
			index: 0,
			state: report.RepoState{ID: "alpha", Repo: "Alpha", Branch: "updated"},
		},
		{
			// With a filter active, the filtered rows are a copy of the report,
			// so renaming the row through the returned pointer leaves the
			// report without a repo for that ID.
			name:  "filtered row ID missing from report",
			index: 0,
			state: report.RepoState{ID: "renamed", Repo: "Beta", Branch: "updated"},
			prepare: func(m *Model) {
				m.GetRepoStateAt(0).ID = "renamed"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := New(stubTheme(), testReport(), 80, 20, Options{})
			m.Filter("Beta")
			if tc.prepare != nil {
				tc.prepare(&m)
			}
			wantReport := append([]report.RepoState(nil), m.report.RepoStates...)
			wantFilteredRepos := append([]report.RepoState(nil), m.filteredRepos...)
			// Rows() returns the table's own slice, so copy each row's cells to
			// detect in-place writes.
			wantRows := make([]table.Row, len(m.tbl.Rows()))
			for i, row := range m.tbl.Rows() {
				wantRows[i] = append(table.Row(nil), row...)
			}

			m.UpdateRepoState(tc.index, tc.state)

			if !reflect.DeepEqual(m.report.RepoStates, wantReport) {
				t.Fatalf("report states = %#v, want unchanged %#v", m.report.RepoStates, wantReport)
			}
			if !reflect.DeepEqual(m.filteredRepos, wantFilteredRepos) {
				t.Fatalf("filtered states = %#v, want unchanged %#v", m.filteredRepos, wantFilteredRepos)
			}
			if !reflect.DeepEqual(m.tbl.Rows(), wantRows) {
				t.Fatalf("table rows = %#v, want unchanged %#v", m.tbl.Rows(), wantRows)
			}
		})
	}
}

func TestFocusAndBlur(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	if !m.tbl.Focused() {
		t.Fatal("new table is not focused")
	}

	m.Blur()
	if m.tbl.Focused() {
		t.Fatal("Blur() left table focused")
	}

	m.Focus()
	if !m.tbl.Focused() {
		t.Fatal("Focus() left table blurred")
	}
}

func TestGetRepoState(t *testing.T) {
	m := New(stubTheme(), testReport(), 80, 20, Options{})
	m.tbl.SetCursor(1)

	if got := m.GetCurrentRepoState(); got == nil || got.ID != "beta" {
		t.Fatalf("GetCurrentRepoState() = %#v, want beta", got)
	}
	if got := m.GetRepoStateAt(0); got == nil || got.ID != "alpha" {
		t.Fatalf("GetRepoStateAt(0) = %#v, want alpha", got)
	}
	if got := m.GetRepoStateAt(-1); got != nil {
		t.Fatalf("GetRepoStateAt(-1) = %#v, want nil", got)
	}
	if got := m.GetRepoStateAt(m.ReposCount()); got != nil {
		t.Fatalf("GetRepoStateAt(count) = %#v, want nil", got)
	}
}

func TestUpdateThemeChangesThemeAndTableStyles(t *testing.T) {
	reportWithRemote := testReport()
	for i := range reportWithRemote.RepoStates {
		reportWithRemote.RepoStates[i].RemoteStatus = []report.RemoteStatus{{Remote: "upstream"}}
	}
	m := New(stubTheme(), reportWithRemote, 80, 20, Options{})
	m.tbl.SetCursor(1)
	before := m.tbl.View()
	beforeStateCell := m.tbl.Rows()[0][3]
	updated := stubTheme()
	updated.Colors.Accent = lipgloss.Color("#123456")
	updated.Styles.Base = lipgloss.NewStyle().PaddingLeft(2)
	updated.Styles.TableHeader = lipgloss.NewStyle().PaddingLeft(3)
	updated.Styles.TableRow = lipgloss.NewStyle().PaddingLeft(2)
	updated.Styles.TableSelectedRow = lipgloss.NewStyle().PaddingLeft(1)

	m.UpdateTheme(updated)

	if !reflect.DeepEqual(m.theme, updated) {
		t.Fatal("model theme was not updated")
	}
	if after := m.tbl.View(); after == before {
		t.Fatal("rendered table did not change after table styles were updated")
	}
	if got := m.tbl.Rows()[0][3]; got == beforeStateCell {
		t.Fatalf("state cell retained old theme styling: %q", got)
	} else if want := getStateColumnStr(reportWithRemote.RepoStates[0], updated); got != want {
		t.Fatalf("state cell = %q, want %q", got, want)
	}

	// Refreshing one row must leave every remote label using the current theme.
	m.UpdateRepoState(0, reportWithRemote.RepoStates[0])
	for i, row := range m.tbl.Rows() {
		if got, want := row[3], "⏳0 ↑0 ↓0   (upstream)"; got != want {
			t.Errorf("row %d state = %q, want %q", i, got, want)
		}
	}
	if got := m.Cursor(); got != 1 {
		t.Errorf("cursor = %d, want 1", got)
	}
}
