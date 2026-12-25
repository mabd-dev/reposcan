package stdout

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mabd-dev/reposcan/pkg/report"
)

// RenderScanReportAsJson prints the ScanReport to stdout as pretty-printed JSON.
func RenderScanReportAsJson(r report.ScanReport) error {
	reportJson, err := json.MarshalIndent(r, "", "    ")
	if err != nil {
		return errors.New("Error convert report to json, message=" + err.Error())
	}

	fmt.Println(string(reportJson))

	return nil
}

// RenderScanReportAsTable prints a plain-text table view of the ScanReport to
// stdout. countStashAsDirty controls whether stash-only repositories are
// included in the header's Dirty count.
func RenderScanReportAsTable(r report.ScanReport, countStashAsDirty bool) error {
	return renderScanReportAsTable(os.Stdout, r, countStashAsDirty)
}

func renderScanReportAsTable(out io.Writer, r report.ScanReport, countStashAsDirty bool) error {
	totalRepos := len(r.RepoStates)
	dirtyRepos := r.DirtyReposCount(countStashAsDirty)

	if err := writeWarnings(out, r.Warnings); err != nil {
		return err
	}
	if err := renderReportHeader(out, r, totalRepos, dirtyRepos); err != nil {
		return err
	}

	if totalRepos == 0 {
		return nil
	}
	return renderReposTable(out, r.RepoStates)
}

func renderReposTable(out io.Writer, repoStates []report.RepoState) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "REPO\tVCS\tBRANCH\tUNCOMMITTED\tREMOTES\tSTASH\tPATH"); err != nil {
		return err
	}
	for _, rs := range repoStates {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%d\t%s\n",
			escapeControlChars(dashIfEmpty(rs.Repo)),
			escapeControlChars(dashIfEmpty(rs.VCSType)),
			escapeControlChars(dashIfEmpty(rs.Branch)),
			len(rs.UncommitedFiles),
			formatRemoteStatuses(rs.RemoteStatus),
			rs.StashCount(),
			escapeControlChars(dashIfEmpty(rs.Path)),
		); err != nil {
			return err
		}
	}
	return w.Flush()
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func formatRemoteStatuses(statuses []report.RemoteStatus) string {
	if len(statuses) == 0 {
		return "-"
	}

	parts := make([]string, 0, len(statuses))
	for _, status := range statuses {
		state := fmt.Sprintf("%s, %s",
			formatAheadBehind("ahead", status.Ahead),
			formatAheadBehind("behind", status.Behind),
		)
		if status.Remote != "" {
			state = escapeControlChars(status.Remote) + ": " + state
		}
		parts = append(parts, state)
	}
	return strings.Join(parts, "; ")
}

func formatAheadBehind(label string, count int) string {
	if count < 0 {
		return label + " ?"
	}
	return fmt.Sprintf("%s %d", label, count)
}

func renderReportHeader(out io.Writer, r report.ScanReport, totalRepos int, dirtyRepos int) error {
	if _, err := fmt.Fprintf(out, "\n\n%s\n%s %s\n",
		BoldS("Repo Scan Report"),
		DimS("Generated at:"), GrayS(r.GeneratedAt.Format(time.RFC3339))); err != nil {
		return err
	}
	if dirtyRepos > 0 {
		_, err := fmt.Fprintf(out, "Total repositories: %s  |  Dirty: %s\n\n",
			BoldS("%d", totalRepos), RedS("%d", dirtyRepos))
		return err
	}
	_, err := fmt.Fprintf(out, "Total repositories: %s  |  Dirty: %s\n\n",
		BoldS("%d", totalRepos), GreenS("%d", dirtyRepos))
	return err
}

// escapeControlChars shows control characters escaped, e.g. a newline as \n,
// so untrusted directory and remote names cannot inject terminal escape
// sequences or break table rows.
func escapeControlChars(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) {
			quoted := strconv.QuoteRune(r)
			b.WriteString(quoted[1 : len(quoted)-1])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// truncateRunes truncates to at most n visible runes (avoids breaking alignment with multibyte chars)
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	// leave space for "..."
	if n <= 3 {
		return string([]rune(s)[:n])
	}
	runes := []rune(s)
	return string(runes[:n-3]) + "..."
}
