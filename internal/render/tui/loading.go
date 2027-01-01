package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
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
	roots := ansi.Truncate(strings.Join(m.configs.Roots, ", "), max(0, min(60, m.width-4)), "…")

	content := lipgloss.JoinVertical(lipgloss.Center,
		spinner+title,
		muted.Render(roots),
		"",
		muted.Render("esc quit"),
	)
	view := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(view)
}
