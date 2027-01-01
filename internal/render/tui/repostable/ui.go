package repostable

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/table"
	"github.com/mabd-dev/reposcan/internal/theme"
	"github.com/mabd-dev/reposcan/pkg/report"
)

const (
	RepoW        = 32
	BranchW      = 20
	VCSW         = 6
	StashW       = 6
	RemoteStateW = 36
)

type columnDef struct {
	title        string
	widthPercent int
	// show controls whether a column is included for the current options.
	// A nil show function means the column is always visible.
	show func(Options) bool
	// cell renders the table cell for this column. It must not be nil because
	// createRows calls it for every active column.
	cell   func(report.RepoState, theme.Theme) string
	expand bool
}

func createColumns(maxWidth int, options Options) []table.Column {
	return columnsFromDefs(maxWidth, activeColumnDefs(options))
}

func columnsFromDefs(maxWidth int, defs []columnDef) []table.Column {
	columns := make([]table.Column, len(defs))
	remaining := maxWidth
	for i, def := range defs {
		width := maxWidth * def.widthPercent / 100
		columns[i] = table.Column{Title: def.title, Width: width}
		remaining -= width
	}
	if remaining > 0 && len(defs) > 0 {
		columns[expandableColumnIndex(defs)].Width += remaining
	}
	return columns
}

func createRows(repoStates []report.RepoState, theme theme.Theme, options Options) []table.Row {
	defs := activeColumnDefs(options)
	rows := make([]table.Row, 0, len(repoStates))
	for _, rs := range repoStates {
		rows = append(rows, createRow(rs, theme, defs))
	}
	return rows
}

func createRow(rs report.RepoState, theme theme.Theme, defs []columnDef) table.Row {
	row := make(table.Row, 0, len(defs))
	for _, def := range defs {
		row = append(row, def.cell(rs, theme))
	}
	return row
}

func repoLabel(rs report.RepoState, t theme.Theme) string {
	folder := filepath.Base(rs.Path)
	if folder == "." || folder == ".." || folder == string(filepath.Separator) || folder == rs.Repo {
		return rs.Repo
	}
	if rs.Repo == "" {
		return folder
	}
	mutedRepo := t.Styles.Base.
		Foreground(t.Colors.Muted).
		Render(fmt.Sprintf("(%s)", rs.Repo))

	return fmt.Sprintf("%s %s", folder, mutedRepo)
}

func activeColumnDefs(options Options) []columnDef {
	defs := []columnDef{
		{
			title:        "Repo",
			widthPercent: RepoW,
			cell:         repoLabel,
		},
		{
			title:        "Branch",
			widthPercent: BranchW,
			cell: func(rs report.RepoState, _ theme.Theme) string {
				return rs.Branch
			},
		},
		{
			title:        "VCS",
			widthPercent: VCSW,
			show: func(options Options) bool {
				return options.ShowVCS
			},
			cell: func(rs report.RepoState, _ theme.Theme) string {
				return rs.VCSType
			},
		},
		{
			title:        "Stash",
			widthPercent: StashW,
			cell: func(rs report.RepoState, _ theme.Theme) string {
				return stashColumnStr(rs)
			},
		},
		{
			title:        "State",
			widthPercent: RemoteStateW,
			expand:       true,
			cell: func(rs report.RepoState, theme theme.Theme) string {
				return getStateColumnStr(rs, theme)
			},
		},
	}

	hiddenWidth := 0
	active := make([]columnDef, 0, len(defs))
	for _, def := range defs {
		if def.show != nil && !def.show(options) {
			hiddenWidth += def.widthPercent
			continue
		}
		active = append(active, def)
	}
	redistributeHiddenWidth(active, hiddenWidth)

	return active
}

func redistributeHiddenWidth(active []columnDef, hiddenWidth int) {
	if hiddenWidth == 0 || len(active) == 0 {
		return
	}
	active[expandableColumnIndex(active)].widthPercent += hiddenWidth
}

func expandableColumnIndex(defs []columnDef) int {
	for i := range defs {
		if defs[i].expand {
			return i
		}
	}
	return len(defs) - 1
}

func stashColumnStr(rs report.RepoState) string {
	n := rs.StashCount()
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d", n)
}

func getStateColumnStr(rs report.RepoState, theme theme.Theme) string {
	parts := []string{}

	uc := len(rs.UncommitedFiles)
	ucStr := fmt.Sprintf("⏳%-d ", uc)

	for _, remoteStatus := range rs.RemoteStatus {
		var statusParts []string

		if remoteStatus.Ahead > 0 {
			statusParts = append(statusParts, fmt.Sprintf("↑%-d", remoteStatus.Ahead))
		} else if remoteStatus.Ahead < 0 {
			statusParts = append(statusParts, "x")
		} else {
			statusParts = append(statusParts, fmt.Sprintf("↑%-d", 0))
		}

		if remoteStatus.Behind > 0 {
			statusParts = append(statusParts, fmt.Sprintf("↓%-d", remoteStatus.Behind))
		} else if remoteStatus.Behind < 0 {
			statusParts = append(statusParts, "x")
		} else {
			statusParts = append(statusParts, fmt.Sprintf("↓%-d", 0))
		}

		if remoteStatus.Remote != "" && !(len(rs.RemoteStatus) == 1 && remoteStatus.Remote == "origin") {
			remoteName := theme.Styles.Base.Render(fmt.Sprintf("(%s)", remoteStatus.Remote))
			statusParts = append(statusParts, remoteName)
		}

		parts = append(parts, strings.Join(statusParts, " "))
	}

	// Combine uncommitted count with all remote statuses, separated by " | "
	s := ucStr
	s += strings.Join(parts, " | ")

	return s
}

func getRepoIndex(repos []report.RepoState, id string) int {
	for i, s := range repos {
		if s.ID == id {
			return i
		}
	}
	return -1
}
