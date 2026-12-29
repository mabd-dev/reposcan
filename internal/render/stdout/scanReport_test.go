package stdout

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mabd-dev/reposcan/pkg/report"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func sampleReport() report.ScanReport {
	return report.ScanReport{
		Version:     1,
		GeneratedAt: time.Date(2025, 8, 31, 22, 0, 0, 0, time.UTC),
		RepoStates: []report.RepoState{
			{Repo: "clean", VCSType: "git", Branch: "main", Path: "/tmp/clean"},
			{Repo: "dirty", VCSType: "git", Branch: "dev", Path: "/tmp/dirty", UncommitedFiles: []string{"a.txt"}},
		},
		Warnings: []string{"test warning"},
	}
}

func TestRenderScanReportAsJson_OutputsValidJSON(t *testing.T) {
	out := captureStdout(t, func() {
		if err := RenderScanReportAsJson(sampleReport()); err != nil {
			t.Fatalf("json render error: %v", err)
		}
	})
	// Verify it is JSON
	var v map[string]any
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out)
	}
	if v["version"].(float64) != 1 {
		t.Fatalf("unexpected version: %v", v["Version"])
	}
}

func TestRenderScanReportAsJson_MarshalError(t *testing.T) {
	// A GeneratedAt year outside [0,9999] makes json.MarshalIndent fail.
	r := report.ScanReport{GeneratedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}

	err := RenderScanReportAsJson(r)
	if err == nil {
		t.Fatal("expected error when report cannot be marshaled")
	}
	if !strings.Contains(err.Error(), "Error convert report to json") {
		t.Fatalf("expected conversion error, got %v", err)
	}
}

func TestRenderReportHeader_WithDirtyRepos(t *testing.T) {
	var buf bytes.Buffer
	if err := renderReportHeader(&buf, sampleReport(), 5, 2); err != nil {
		t.Fatalf("header error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "Repo Scan Report") {
		t.Fatalf("expected title, got %q", out)
	}
	if !strings.Contains(out, "Generated at:") {
		t.Fatalf("expected generated-at line, got %q", out)
	}
	if !strings.Contains(out, "Total repositories:") {
		t.Fatalf("expected total-repos line, got %q", out)
	}
}

func TestRenderReportHeader_NoDirtyRepos(t *testing.T) {
	var buf bytes.Buffer
	if err := renderReportHeader(&buf, sampleReport(), 3, 0); err != nil {
		t.Fatalf("header error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "Total repositories:") {
		t.Fatalf("expected total-repos line, got %q", out)
	}
}

func TestTruncateRunes(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{in: "hello", n: 0, want: ""},
		{in: "hello", n: -1, want: ""},
		{in: "hey", n: 3, want: "hey"},
		{in: "hello world", n: 5, want: "he..."},
		{in: "abcdef", n: 3, want: "abc"},
		{in: "ééééé", n: 4, want: "é..."},
	}

	for _, tc := range cases {
		if got := truncateRunes(tc.in, tc.n); got != tc.want {
			t.Fatalf("truncateRunes(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
		}
	}
}

func lineContaining(t *testing.T, out, substr string) string {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, substr) {
			return line
		}
	}
	t.Fatalf("no line containing %q in output:\n%s", substr, out)
	return ""
}

func TestRenderScanReportAsTable_PrintsHeaderRowsAndWarnings(t *testing.T) {
	var err error
	out := captureStdout(t, func() {
		err = RenderScanReportAsTable(sampleReport(), false)
	})
	if err != nil {
		t.Fatalf("table render error: %v", err)
	}

	for _, want := range []string{
		"Warning: test warning",
		"Repo Scan Report",
		"Generated at: 2025-08-31T22:00:00Z",
		"Total repositories: 2  |  Dirty: 1",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output:\n%s", want, out)
		}
	}

	header := lineContaining(t, out, "REPO")
	wantHeader := []string{"REPO", "VCS", "BRANCH", "UNCOMMITTED", "REMOTES", "STASH", "PATH"}
	if got := strings.Fields(header); !slices.Equal(got, wantHeader) {
		t.Fatalf("table header = %#v, want %#v", got, wantHeader)
	}

	cleanRow := lineContaining(t, out, "/tmp/clean")
	wantClean := []string{"clean", "git", "main", "0", "-", "0", "/tmp/clean"}
	if got := strings.Fields(cleanRow); !slices.Equal(got, wantClean) {
		t.Fatalf("clean row = %#v, want %#v", got, wantClean)
	}

	dirtyRow := lineContaining(t, out, "/tmp/dirty")
	wantDirty := []string{"dirty", "git", "dev", "1", "-", "0", "/tmp/dirty"}
	if got := strings.Fields(dirtyRow); !slices.Equal(got, wantDirty) {
		t.Fatalf("dirty row = %#v, want %#v", got, wantDirty)
	}
}

func TestRenderScanReportAsTable_FormatsRemotesStashesAndUnknownCounts(t *testing.T) {
	r := report.ScanReport{
		GeneratedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		RepoStates: []report.RepoState{
			{
				Repo:            "ahead",
				VCSType:         "jj",
				Branch:          "feature/x",
				Path:            "/tmp/ahead",
				UncommitedFiles: []string{"a.txt", "b.txt"},
				Stashes:         []string{"wip"},
				RemoteStatus: []report.RemoteStatus{
					{Remote: "origin", Ahead: 1, Behind: 0},
					{Remote: "fork", Ahead: 0, Behind: 2},
				},
			},
			{
				Repo:    "no-upstream",
				VCSType: "git",
				Branch:  "",
				Path:    "/tmp/no-upstream",
				RemoteStatus: []report.RemoteStatus{
					{Ahead: -1, Behind: -1},
				},
			},
		},
	}

	var err error
	out := captureStdout(t, func() {
		err = RenderScanReportAsTable(r, false)
	})
	if err != nil {
		t.Fatalf("table render error: %v", err)
	}

	aheadRow := lineContaining(t, out, "/tmp/ahead")
	for _, want := range []string{
		"ahead", "jj", "feature/x", "2",
		"origin: ahead 1, behind 0; fork: ahead 0, behind 2",
		"1", "/tmp/ahead",
	} {
		if !strings.Contains(aheadRow, want) {
			t.Fatalf("ahead row missing %q: %q", want, aheadRow)
		}
	}

	noUpstreamRow := lineContaining(t, out, "/tmp/no-upstream")
	for _, want := range []string{"no-upstream", "git", "-", "0", "ahead ?, behind ?", "0", "/tmp/no-upstream"} {
		if !strings.Contains(noUpstreamRow, want) {
			t.Fatalf("no-upstream row missing %q: %q", want, noUpstreamRow)
		}
	}
}

func TestRenderScanReportAsTable_CountStashAsDirty(t *testing.T) {
	r := report.ScanReport{
		GeneratedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		RepoStates: []report.RepoState{
			{Repo: "stashed", VCSType: "git", Branch: "main", Path: "/tmp/stashed", Stashes: []string{"wip"}},
		},
	}

	var counted, plain string
	counted = captureStdout(t, func() {
		if err := RenderScanReportAsTable(r, true); err != nil {
			t.Fatalf("table render error: %v", err)
		}
	})
	plain = captureStdout(t, func() {
		if err := RenderScanReportAsTable(r, false); err != nil {
			t.Fatalf("table render error: %v", err)
		}
	})

	if !strings.Contains(counted, "Total repositories: 1  |  Dirty: 1") {
		t.Fatalf("countStashAsDirty=true header missing dirty stash repo:\n%s", counted)
	}
	if !strings.Contains(plain, "Total repositories: 1  |  Dirty: 0") {
		t.Fatalf("countStashAsDirty=false header should not count stash repo:\n%s", plain)
	}
}

func TestRenderScanReportAsTable_EmptyReport(t *testing.T) {
	r := report.ScanReport{GeneratedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}

	var err error
	out := captureStdout(t, func() {
		err = RenderScanReportAsTable(r, false)
	})
	if err != nil {
		t.Fatalf("table render error: %v", err)
	}
	if !strings.Contains(out, "Total repositories: 0  |  Dirty: 0") {
		t.Fatalf("empty report header missing:\n%s", out)
	}
	if strings.Contains(out, "REPO") {
		t.Fatalf("empty report should not print table headers:\n%s", out)
	}
}

func TestWarnings(t *testing.T) {
	out := captureStdout(t, func() {
		Warnings([]string{"w1", "w2"})
	})

	if !strings.Contains(out, "Warning:") || !strings.Contains(out, "w1") || !strings.Contains(out, "w2") {
		t.Fatalf("expected warning lines, got %q", out)
	}
}

func TestWarning(t *testing.T) {
	out := captureStdout(t, func() {
		Warning("single warning")
	})

	if !strings.Contains(out, "Warning:") || !strings.Contains(out, "single warning") {
		t.Fatalf("expected single warning line, got %q", out)
	}
}

func TestError(t *testing.T) {
	out := captureStdout(t, func() {
		Error("something failed")
	})

	if !strings.Contains(out, "Error:") || !strings.Contains(out, "something failed") {
		t.Fatalf("expected error line, got %q", out)
	}
}

func TestRenderScanReportAsTable_EscapesControlChars(t *testing.T) {
	r := report.ScanReport{
		GeneratedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		RepoStates: []report.RepoState{
			{
				Repo:    "evil\x1b]52;c;ZGF0YQ\x07",
				VCSType: "git",
				Branch:  "ma\tster\nline2",
				Path:    "/tmp/evil\x1b[31m\nrow",
				RemoteStatus: []report.RemoteStatus{
					{Remote: "or\x1bigin", Ahead: 1, Behind: 0},
				},
			},
		},
		Warnings: []string{"cannot read /tmp/evil\x1b[2J\x07\rpath"},
	}

	var buf bytes.Buffer
	if err := renderScanReportAsTable(&buf, r, false); err != nil {
		t.Fatalf("table render error: %v", err)
	}
	out := buf.String()

	for _, forbidden := range []string{"\x1b", "\x07", "\r"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("output contains raw control character %q:\n%q", forbidden, out)
		}
	}
	if got := strings.Count(out, "\n"); got != 9 {
		// warning, two blank lines, title, generated-at, totals, blank line, header, one row
		t.Fatalf("expected 9 newlines (no injected rows), got %d:\n%q", got, out)
	}
	for _, want := range []string{
		`evil\x1b]52;c;ZGF0YQ\a`,
		`ma\tster\nline2`,
		`/tmp/evil\x1b[31m\nrow`,
		`or\x1bigin: ahead 1, behind 0`,
		`Warning: cannot read /tmp/evil\x1b[2J\a\rpath`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("escaped output missing %q:\n%s", want, out)
		}
	}
}

type failingWriter struct {
	err       error
	failAfter int
	writes    int
}

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.writes >= w.failAfter {
		return 0, w.err
	}
	w.writes++
	return len(p), nil
}

func TestRenderScanReportAsTable_ReturnsWriteErrors(t *testing.T) {
	writeErr := errors.New("write /dev/full")
	generatedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	for _, tc := range []struct {
		name      string
		r         report.ScanReport
		failAfter int
	}{
		{
			name:      "empty report header write error",
			r:         report.ScanReport{GeneratedAt: generatedAt},
			failAfter: 0,
		},
		{
			name:      "empty report second header line write error",
			r:         report.ScanReport{GeneratedAt: generatedAt},
			failAfter: 1,
		},
		{
			name:      "table flush write error with rows",
			r:         report.ScanReport{GeneratedAt: generatedAt, RepoStates: []report.RepoState{{Repo: "r", Path: "/tmp/r"}}},
			failAfter: 3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &failingWriter{err: writeErr, failAfter: tc.failAfter}
			err := renderScanReportAsTable(w, tc.r, false)
			if !errors.Is(err, writeErr) {
				t.Fatalf("expected write error, got %v", err)
			}
		})
	}
}

func TestRenderScanReportAsTable_WarningWriteError(t *testing.T) {
	writeErr := errors.New("closed")
	w := &failingWriter{err: writeErr}
	r := report.ScanReport{
		GeneratedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Warnings:    []string{"w"},
	}
	if err := renderScanReportAsTable(w, r, false); !errors.Is(err, writeErr) {
		t.Fatalf("expected warning write error, got %v", err)
	}
}
