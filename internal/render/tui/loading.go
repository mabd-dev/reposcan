package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mabd-dev/reposcan/internal/utils"
)

// loadingView is the screen shown during the first scan and every refresh.
func (m Model) loadingView() string {
	c := m.theme.Colors
	muted := m.theme.Styles.Muted

	title := "Scanning repositories"
	if !m.scanReport.GeneratedAt.IsZero() {
		title = "Refreshing repositories"
	}
	title = m.theme.Styles.Base.Foreground(c.Foreground).Bold(true).Render(title)
	spinner := m.theme.Styles.Base.Foreground(c.Accent).Render(m.spinner.View())
	roots := make([]string, len(m.configs.Roots))
	for i, root := range m.configs.Roots {
		roots[i] = utils.EscapeControlChars(root)
	}
	rootsLine := ansi.Truncate(strings.Join(roots, ", "), max(0, min(60, m.width-4)), "…")

	content := lipgloss.JoinVertical(lipgloss.Center,
		spinner+title,
		muted.Render(rootsLine),
		"",
		muted.Render("esc quit"),
	)
	view := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(view)
}
