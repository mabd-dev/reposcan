package tui

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mabd-dev/reposcan/internal/config"
	"github.com/mabd-dev/reposcan/internal/render/tui/prefs"
	"github.com/mabd-dev/reposcan/pkg/report"
)

// startupModel returns the same model Render starts the program with.
func startupModel(t *testing.T, root string) Model {
	t.Helper()
	cfg := config.Defaults()
	cfg.Roots = []string{root}
	cfg.DirIgnore = nil
	cfg.Only = config.OnlyAll
	m, err := newModel(cfg, prefs.Defaults())
	if err != nil {
		t.Fatalf("newModel: %v", err)
	}
	return m
}

func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	nm, cmd := m.Update(msg)
	return nm.(Model), cmd
}

func TestInitialLoad_ShowsLoadingThenScannedRepos(t *testing.T) {
	root := t.TempDir()
	repoPath := filepath.Join(root, "startup-repo")
	if out, err := exec.Command("git", "init", repoPath).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	m := startupModel(t, root)
	scan := m.Init()
	if scan == nil {
		t.Fatal("Init did not start a scan")
	}
	if view := m.View().Content; !strings.Contains(view, "Scanning repositories") {
		t.Fatalf("first view = %q, want the loading screen", view)
	}

	// Bubble Tea sends the terminal size at startup, usually before the scan ends.
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	if view := m.View().Content; !strings.Contains(view, "Scanning repositories") {
		t.Fatalf("view after resize = %q, want the loading screen", view)
	}

	m, _ = update(t, m, scan().(tea.BatchMsg)[0]())

	view := m.View().Content
	for _, want := range []string{"1 repos", "startup-repo"} {
		if !strings.Contains(view, want) {
			t.Errorf("loaded view missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "Scanning repositories") {
		t.Errorf("loading screen still shown:\n%s", view)
	}
	if m.width != 140 || m.height != 40 {
		t.Errorf("size = %dx%d, want the 140x40 received while loading", m.width, m.height)
	}
	if rs := m.reposTable.GetCurrentRepoState(); rs == nil || rs.Repo != "startup-repo" {
		t.Errorf("selected repo = %+v, want startup-repo", rs)
	}
	// Render returns this report to the root command.
	if len(m.scanReport.RepoStates) != 1 || m.scanReport.GeneratedAt.IsZero() {
		t.Errorf("scanReport = %+v, want the finished scan", m.scanReport)
	}
}

func TestInitialLoad_NoReposFound(t *testing.T) {
	m := startupModel(t, t.TempDir())
	m, _ = update(t, m, m.Init()().(tea.BatchMsg)[0]())

	if view := m.View().Content; !strings.Contains(view, "0 repos") {
		t.Fatalf("expected an empty table, got:\n%s", view)
	}
}

func TestInitialLoad_KeysWhileLoading(t *testing.T) {
	for _, key := range []string{"q", "r", "/", "?", "ctrl+t", "c", "j", "k", "l", "h"} {
		t.Run("ignores "+key, func(t *testing.T) {
			m, cmd := update(t, startupModel(t, t.TempDir()), tea.KeyPressMsg{Text: key})
			if cmd != nil {
				t.Error("key started a command")
			}
			if !m.loading || m.currentFocus() != FocusReposTable {
				t.Errorf("loading = %v, focus = %v; want unchanged", m.loading, m.currentFocus())
			}

			// The report must still be applied, with the first repo selected.
			m, _ = update(t, m, generateReportResponse{report: sampleScanReport()})
			if rs := m.reposTable.GetCurrentRepoState(); m.loading || rs == nil || rs.Repo != "alpha" {
				t.Errorf("loading = %v, selected = %+v; want alpha loaded", m.loading, rs)
			}
		})
	}

	for _, key := range []string{"esc", "ctrl+c"} {
		t.Run("quits on "+key, func(t *testing.T) {
			_, cmd := update(t, startupModel(t, t.TempDir()), tea.KeyPressMsg{Text: key})
			if cmd == nil {
				t.Fatal("expected a quit command")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("expected tea.QuitMsg")
			}
		})
	}
}

func TestRefresh_KeepsOldReportUntilNewOneArrives(t *testing.T) {
	m := startupModel(t, t.TempDir())
	first := sampleScanReport()
	first.GeneratedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	m, _ = update(t, m, generateReportResponse{report: first})

	m, cmd := update(t, m, tea.KeyPressMsg{Text: "r"})
	if cmd == nil || !strings.Contains(m.View().Content, "Refreshing repositories") {
		t.Fatal("expected refresh to start a scan and show the loading screen")
	}
	if len(m.scanReport.RepoStates) != 2 {
		t.Fatalf("quitting during a refresh would lose the last report: %+v", m.scanReport)
	}

	m, _ = update(t, m, generateReportResponse{report: report.ScanReport{
		RepoStates: []report.RepoState{{Repo: "gamma", ID: "g", Path: "/tmp/gamma"}},
	}})
	if len(m.scanReport.RepoStates) != 1 || m.scanReport.RepoStates[0].Repo != "gamma" {
		t.Fatalf("scanReport = %+v, want the refreshed report", m.scanReport)
	}
}

func TestRender_QuitDuringScan(t *testing.T) {
	quit := tea.KeyPressMsg{Text: "q"}
	cancel := tea.KeyPressMsg{Text: "ctrl+c"} // q is ignored while loading
	loaded := generateReportResponse{report: sampleScanReport()}
	loaded.report.GeneratedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	empty := generateReportResponse{report: report.ScanReport{GeneratedAt: loaded.report.GeneratedAt}}

	tests := []struct {
		name      string
		msgs      []tea.Msg
		wantErr   error
		wantRepos int
	}{
		{name: "first scan is cancelled", msgs: []tea.Msg{cancel}, wantErr: ErrScanCancelled},
		{name: "after the scan returns its report", msgs: []tea.Msg{loaded, quit}, wantRepos: 2},
		{name: "a finished scan with no repos is not cancelled", msgs: []tea.Msg{empty, quit}},
		{
			name:      "refresh returns the previous report",
			msgs:      []tea.Msg{loaded, tea.KeyPressMsg{Text: "r"}, cancel},
			wantRepos: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldRunProgram := runProgram
			t.Cleanup(func() { runProgram = oldRunProgram })
			runProgram = func(m Model) (tea.Model, error) {
				var cmd tea.Cmd
				for _, msg := range tt.msgs {
					m, cmd = update(t, m, msg)
				}
				if cmd == nil {
					t.Fatal("last key did not quit")
				}
				if _, ok := cmd().(tea.QuitMsg); !ok {
					t.Fatal("last key did not quit")
				}
				return m, nil
			}

			got, err := Render(config.Defaults(), prefs.Defaults())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Render error = %v, want %v", err, tt.wantErr)
			}
			if len(got.RepoStates) != tt.wantRepos {
				t.Fatalf("Render returned %d repos, want %d", len(got.RepoStates), tt.wantRepos)
			}
		})
	}
}
