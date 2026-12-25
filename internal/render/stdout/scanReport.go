package stdout

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"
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
	totalRepos := len(r.RepoStates)
	dirtyRepos := r.DirtyReposCount(countStashAsDirty)

	Warnings(r.Warnings)
	renderReportHeader(r, totalRepos, dirtyRepos)

	if totalRepos == 0 {
		return nil
	}
	return renderReposTable(r.RepoStates)
}

func renderReposTable(repoStates []report.RepoState) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "REPO\tVCS\tBRANCH\tUNCOMMITTED\tREMOTES\tSTASH\tPATH"); err != nil {
		return err
	}
	for _, rs := range repoStates {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%d\t%s\n",
			dashIfEmpty(rs.Repo),
			dashIfEmpty(rs.VCSType),
			dashIfEmpty(rs.Branch),
			len(rs.UncommitedFiles),
			formatRemoteStatuses(rs.RemoteStatus),
			rs.StashCount(),
			dashIfEmpty(rs.Path),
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
			state = status.Remote + ": " + state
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

func renderReportHeader(r report.ScanReport, totalRepos int, dirtyRepos int) {
	fmt.Printf("\n\n")
	fmt.Printf("%s\n", BoldS("Repo Scan Report"))
	fmt.Printf("%s %s\n", DimS("Generated at:"), GrayS(r.GeneratedAt.Format(time.RFC3339)))
	if dirtyRepos > 0 {
		fmt.Printf("Total repositories: %s  |  Dirty: %s\n\n",
			BoldS("%d", totalRepos), RedS("%d", dirtyRepos))
	} else {
		fmt.Printf("Total repositories: %s  |  Dirty: %s\n\n",
			BoldS("%d", totalRepos), GreenS("%d", dirtyRepos))
	}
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
