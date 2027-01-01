package reposcan

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mabd-dev/reposcan/internal/config"
	"github.com/mabd-dev/reposcan/internal/render/tui"
	"github.com/mabd-dev/reposcan/internal/render/tui/prefs"
	"github.com/mabd-dev/reposcan/pkg/report"
)

func TestRootCmdRunE(t *testing.T) {
	tests := []struct {
		name string
		// setup prepares the isolated home and returns the CLI args to parse.
		setup   func(t *testing.T, home string) []string
		wantErr string
	}{
		{
			name: "rejects an invalid output flag",
			setup: func(t *testing.T, home string) []string {
				return []string{"-r", t.TempDir(), "-o", "yaml"}
			},
			wantErr: "yaml",
		},
		{
			name: "rejects a root that does not exist",
			setup: func(t *testing.T, home string) []string {
				return []string{"-r", filepath.Join(home, "missing")}
			},
			wantErr: "invalid configuration",
		},
		{
			name: "rejects an invalid config value no flag overrides",
			setup: func(t *testing.T, home string) []string {
				writeConfig(t, home, fmt.Sprintf("roots = [%q]\nonly = \"dirty\"\n\n[output]\ntype = \"json\"\n", filepath.Join(home, "missing")))
				return nil
			},
			wantErr: "invalid configuration",
		},
		{
			name: "fails when the config path cannot be read",
			setup: func(t *testing.T, home string) []string {
				if runtime.GOOS == "windows" {
					t.Skip("Windows reports a path through a file as not-exist")
				}
				// A file where the config dir should be makes os.Stat fail with ENOTDIR.
				if err := os.WriteFile(filepath.Join(home, ".config"), nil, 0o644); err != nil {
					t.Fatal(err)
				}
				return []string{"-r", t.TempDir()}
			},
			wantErr: "not a directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := isolateHome(t)
			cmd := newRootFlagsCmd()
			parseFlags(t, cmd, tt.setup(t, home)...)

			var err error
			captureStdout(t, func() { err = RootCmd.RunE(cmd, nil) })

			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRootCmdRunE_WritesJSONToStdoutAndOutputDir(t *testing.T) {
	isolateHome(t)
	root := t.TempDir()
	outDir := t.TempDir()

	cmd := newRootFlagsCmd()
	parseFlags(t, cmd, "-r", root, "-o", "json", "--json-output-path", outDir, "--no-telemetry")

	var err error
	out := captureStdout(t, func() { err = RootCmd.RunE(cmd, nil) })
	if err != nil {
		t.Fatalf("RunE: %v", err)
	}

	// json.Unmarshal accepts "null", so also require a populated field.
	var stdoutReport report.ScanReport
	if err := json.Unmarshal([]byte(out), &stdoutReport); err != nil || stdoutReport.GeneratedAt.IsZero() {
		t.Fatalf("stdout is not a JSON scan report (err=%v):\n%s", err, out)
	}

	files, err := filepath.Glob(filepath.Join(outDir, "ScanReport *.json"))
	if err != nil || len(files) != 1 {
		t.Fatalf("expected one report file in %s, got %v (err=%v)", outDir, files, err)
	}
	saved, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != strings.TrimSuffix(out, "\n") {
		t.Fatalf("saved report differs from stdout:\n%s\nvs\n%s", saved, out)
	}
}

func TestRootCmdRunE_FlagOverridesInvalidConfigValue(t *testing.T) {
	home := isolateHome(t)
	writeConfig(t, home, fmt.Sprintf("roots = [%q]\nonly = \"dirty\"\n\n[output]\ntype = \"json\"\n", filepath.Join(home, "missing")))

	cmd := newRootFlagsCmd()
	parseFlags(t, cmd, "-r", t.TempDir(), "--no-telemetry")

	var err error
	out := captureStdout(t, func() { err = RootCmd.RunE(cmd, nil) })
	if err != nil {
		t.Fatalf("expected -r to replace the missing config root, got %v", err)
	}
	var scanReport report.ScanReport
	if err := json.Unmarshal([]byte(out), &scanReport); err != nil || scanReport.GeneratedAt.IsZero() {
		t.Fatalf("expected a JSON scan report on stdout (err=%v):\n%s", err, out)
	}
}

// "table" was the default output before v1.3.7, so older config files may still have it.
func TestRootCmdRunE_TableConfigOpensTUI(t *testing.T) {
	home := isolateHome(t)
	writeConfig(t, home, fmt.Sprintf("roots = [%q]\nonly = \"dirty\"\n\n[output]\ntype = \"table\"\n", t.TempDir()))

	errTUI := errors.New("tui opened")
	oldRenderTUI := renderTUI
	t.Cleanup(func() { renderTUI = oldRenderTUI })
	renderTUI = func(config.Config, prefs.Prefs) (report.ScanReport, error) {
		return report.ScanReport{}, errTUI
	}

	cmd := newRootFlagsCmd()
	parseFlags(t, cmd, "--no-telemetry")

	if err := RootCmd.RunE(cmd, nil); !errors.Is(err, errTUI) {
		t.Fatalf("expected the TUI to open, got %v", err)
	}
}

// Flags are registered with zero values so --help shows no defaults that
// could contradict the user's config.toml.
func TestRootCmd_HelpShowsNoDefaults(t *testing.T) {
	if usage := RootCmd.PersistentFlags().FlagUsages(); strings.Contains(usage, "(default") {
		t.Fatalf("help output shows a default value:\n%s", usage)
	}
}

func TestRun_Telemetry(t *testing.T) {
	// Exercise a source build without sending events or triggering the
	// separate first-run notice.
	t.Setenv("CI", "true")
	oldToken := mixpanelToken
	mixpanelToken = ""
	t.Cleanup(func() { mixpanelToken = oldToken })

	tests := []struct {
		name        string
		debug       bool
		noTelemetry bool
		wantEvent   bool
	}{
		{name: "no event without a token"},
		{name: "debug writes a local event to stderr", debug: true, wantEvent: true},
		{name: "no telemetry overrides debug", debug: true, noTelemetry: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateHome(t)
			cfg := config.Defaults()
			cfg.Roots = []string{t.TempDir()}
			cfg.Output.Type = config.OutputJson
			cfg.Debug = tt.debug
			cfg.NoTelemetry = tt.noTelemetry

			var err error
			var diagnostics string
			out := captureStdout(t, func() {
				diagnostics = captureStream(t, &os.Stderr, func() { err = run(cfg) })
			})
			if err != nil {
				t.Fatalf("run: %v", err)
			}

			if !json.Valid([]byte(out)) {
				t.Fatalf("stdout is not a JSON report: %q", out)
			}
			if got := strings.Contains(diagnostics, `event="usage"`); got != tt.wantEvent {
				t.Fatalf("usage event = %v, want %v; stderr: %q", got, tt.wantEvent, diagnostics)
			}
		})
	}
}

// The TUI runs the scan itself, so telemetry and the saved file must use the
// report it returns.
func TestRun_InteractiveUsesReportFromTUI(t *testing.T) {
	t.Setenv("CI", "true")
	oldToken, oldRenderTUI := mixpanelToken, renderTUI
	t.Cleanup(func() { mixpanelToken, renderTUI = oldToken, oldRenderTUI })
	mixpanelToken = ""

	tuiReport := report.ScanReport{
		GeneratedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		RepoStates:  []report.RepoState{{ID: "a", Repo: "alpha"}, {ID: "b", Repo: "beta"}},
	}

	errTUI := errors.New("tui failed")
	tests := []struct {
		name      string
		tuiErr    error
		wantErr   error
		wantFiles int
	}{
		{name: "saves and counts the returned report", wantFiles: 1},
		{name: "tui error saves and sends nothing", tuiErr: errTUI, wantErr: errTUI},
		{name: "quitting during the scan exits cleanly, saves and sends nothing", tuiErr: tui.ErrScanCancelled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateHome(t)
			outDir := t.TempDir()
			cfg := config.Defaults()
			cfg.Roots = []string{t.TempDir()} // empty: a scan outside the TUI would find 0 repos
			cfg.Output.Type = config.OutputInteractive
			cfg.Output.JSONPath = outDir
			cfg.Debug = true
			renderTUI = func(config.Config, prefs.Prefs) (report.ScanReport, error) {
				return tuiReport, tt.tuiErr
			}

			var err error
			diagnostics := captureStream(t, &os.Stderr, func() { err = run(cfg) })
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("run error = %v, want %v", err, tt.wantErr)
			}

			files, _ := filepath.Glob(filepath.Join(outDir, "*.json"))
			if len(files) != tt.wantFiles {
				t.Fatalf("report files = %v, want %d", files, tt.wantFiles)
			}
			if got := strings.Contains(diagnostics, `event="usage"`); got != (tt.tuiErr == nil) {
				t.Fatalf("usage event sent = %v; stderr: %q", got, diagnostics)
			}
			if tt.tuiErr != nil {
				return
			}
			if !strings.Contains(diagnostics, `"repo_count":2`) {
				t.Errorf("usage event does not count the TUI report: %q", diagnostics)
			}

			data, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			var saved report.ScanReport
			if err := json.Unmarshal(data, &saved); err != nil {
				t.Fatal(err)
			}
			if len(saved.RepoStates) != 2 || !saved.GeneratedAt.Equal(tuiReport.GeneratedAt) {
				t.Fatalf("saved report = %+v, want the one from the TUI", saved)
			}
		})
	}
}

func TestRun_JSONOutputPathError(t *testing.T) {
	isolateHome(t)
	// A regular file cannot be used as the report directory.
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Defaults()
	cfg.Roots = []string{t.TempDir()}
	cfg.Output.Type = config.OutputNone
	cfg.Output.JSONPath = notADir
	cfg.NoTelemetry = true

	if err := run(cfg); err == nil {
		t.Fatal("expected an error writing the report under a regular file")
	}
}
