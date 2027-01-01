// Package tui renders scan report in an interactive table
package tui

import (
	"errors"
	"fmt"
	"os"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/mabd-dev/reposcan/internal"
	"github.com/mabd-dev/reposcan/internal/config"
	"github.com/mabd-dev/reposcan/internal/logger"
	"github.com/mabd-dev/reposcan/internal/render/tui/alerts"
	"github.com/mabd-dev/reposcan/internal/render/tui/colorschemeswitcher"
	"github.com/mabd-dev/reposcan/internal/render/tui/prefs"
	"github.com/mabd-dev/reposcan/internal/render/tui/repodetails"
	"github.com/mabd-dev/reposcan/internal/render/tui/repostable"
	rth "github.com/mabd-dev/reposcan/internal/render/tui/repostableheader"
	"github.com/mabd-dev/reposcan/internal/theme"
	"github.com/mabd-dev/reposcan/pkg/report"
	"golang.design/x/clipboard"
)

// ErrScanCancelled is returned by Render when the user quits before the first
// scan finishes, so there is no report to return.
var ErrScanCancelled = errors.New("scan cancelled")

// runProgram is a variable so tests can run Render without a terminal.
var runProgram = func(m Model) (tea.Model, error) {
	return tea.NewProgram(m, tea.WithOutput(os.Stdout)).Run()
}

var (
	totalWidth  int = 100
	totalHeight int = 30

	// width with respect to total window width
	sizeReposTableWidthPercent int = 90

	// height with respect to total window height
	sizeReposTableHeightPercent int = 50
)

func (m Model) Init() tea.Cmd {
	gr := generateReport{m.configs}
	return tea.Batch(gr.Cmd(), m.spinner.Tick)
}

// newModel returns the model the TUI starts with: loading, with an empty report
// that is replaced once the scan started by Init finishes.
func newModel(configs config.Config, tuiPrefs prefs.Prefs) (Model, error) {
	colors, err := theme.CreateColors(tuiPrefs.ColorScheme)
	if err != nil {
		return Model{}, err
	}

	theme := theme.Theme{
		Colors: colors,
		Styles: theme.CreateStyles(colors),
	}

	scanReport := report.ScanReport{}

	reposTable := repostable.New(
		theme,
		scanReport,
		totalWidth*sizeReposTableWidthPercent/100,
		totalHeight*sizeReposTableHeightPercent/100,
		repostable.Options{
			ShowVCS: configs.ShowVCSColumn(),
		},
	)

	reposTableHeader := rth.Header{
		Theme: theme,
	}
	reposTableHeader.SetReport(scanReport, configs.CountStashAsDirty)

	var repoDetails repodetails.Model
	if len(scanReport.RepoStates) == 0 {
		repoDetails = repodetails.New(nil, theme)
	} else {
		repoDetails = repodetails.New(&scanReport.RepoStates[0], theme)
	}

	themeSwitcher := colorschemeswitcher.New(theme, totalHeight)

	return Model{
		loading:             true,
		spinner:             spinner.New(spinner.WithSpinner(spinner.Dot)),
		configs:             configs,
		prefs:               tuiPrefs,
		vcsRegistry:         internal.NewVCSRegistry(),
		reposTable:          reposTable,
		repoDetails:         repoDetails,
		rtHeader:            reposTableHeader,
		colorSchemeSwitcher: themeSwitcher,
		alerts:              alerts.New(theme),
		width:               totalWidth,
		height:              totalHeight,
		reposFilter:         createRrepoFilter(),
		theme:               theme,
		focusStack:          []FocusState{FocusReposTable},
	}, nil
}

// Render runs a Bubble Tea UI that shows a loading screen while it scans, then
// renders the ScanReport in a table. It returns the last completed report.
func Render(
	configs config.Config,
	tuiPrefs prefs.Prefs,
) (report.ScanReport, error) {
	m, err := newModel(configs, tuiPrefs)
	if err != nil {
		return report.ScanReport{}, err
	}

	err = clipboard.Init()
	if err != nil {
		logger.Warn(err.Error())
	}

	finalModel, err := runProgram(m)
	if err != nil {
		return report.ScanReport{}, err
	}

	fm, ok := finalModel.(Model)
	if !ok {
		return report.ScanReport{}, fmt.Errorf("unexpected model type %T", finalModel)
	}

	if fm.scanReport.GeneratedAt.IsZero() {
		return report.ScanReport{}, ErrScanCancelled
	}

	return fm.scanReport, err
}

func createRrepoFilter() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "Filter by repo, branch or path"
	//ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(100)
	return ti
}
