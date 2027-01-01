package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mabd-dev/reposcan/internal/render/tui/alerts"
	"github.com/mabd-dev/reposcan/internal/render/tui/common"
	"github.com/mabd-dev/reposcan/internal/render/tui/overlay"
)

func (m Model) View() tea.View {
	if m.loading {
		view := tea.NewView(m.loadingView())
		view.AltScreen = true
		return view
	}

	footer := lipgloss.NewStyle().Width(m.width).Render(m.getFooterView())
	m.rtHeader.Theme = m.theme
	header := lipgloss.NewStyle().Width(m.width).Render(m.rtHeader.View())

	// Calculate heights
	footerHeight := lipgloss.Height(footer)
	headerHeight := lipgloss.Height(header)
	bodyHeight := m.height - headerHeight - footerHeight

	reposTableHeight := bodyHeight * sizeReposTableHeightPercent / 100
	m.reposTable = m.reposTable.UpdateWindowSize(m.width, reposTableHeight)
	reposTable := m.reposTable.View()

	m.repoDetails.UpdateData(m.reposTable.GetCurrentRepoState())
	m.repoDetails.UpdateSize(bodyHeight - reposTableHeight)
	reposDetails := m.repoDetails.View()

	body := lipgloss.JoinVertical(lipgloss.Left, reposTable, reposDetails)
	body = lipgloss.NewStyle().
		Width(m.width).
		Height(bodyHeight).
		MaxHeight(bodyHeight).
		Render(body)

	view := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)

	view = lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Render(view)

	view = m.renderAlerts(view, m.alerts.AlertStates(m.width, m.height))

	switch m.currentFocus() {
	case FocusHelpPopup:
		helpView := generateHelpPopup(m.theme, reposTableKeybindings)

		view = overlay.PlaceOverlayWithPosition(
			overlay.OverlayPositionCenter,
			m.width, m.height,
			helpView, view,
			true,
			overlay.WithWhitespaceChars(" "), // fill empty space
		)
	case FocusThemeSwitcher:
		themeSwitcherView := m.colorSchemeSwitcher.View()

		view = overlay.PlaceOverlayWithPosition(
			overlay.OverlayPositionCenter,
			m.width, m.height,
			themeSwitcherView, view,
			true,
			overlay.WithWhitespaceChars(" "), // fill empty space
		)
	}

	v := tea.NewView(view)
	v.AltScreen = true
	return v
}

func (m *Model) getFooterView() string {
	// The theme switcher shows its own keybindings, even with a repos filter applied
	if m.IsReposFilterVisible() && m.currentFocus() != FocusThemeSwitcher {
		//if m.reposFilter.show {
		return m.theme.Styles.Base.
			Foreground(m.theme.Colors.Foreground).
			Render(m.reposFilter.View())
	}

	return m.generateKeybindingsFooterView()
}

func (m *Model) generateKeybindingsFooterView() string {
	keybindings := m.keybindings()

	addKeybinding := false
	switch m.currentFocus() {
	case FocusReposTable:
		addKeybinding = true
	}

	if addKeybinding {
		keybindings = append(keybindings, common.Keybinding{
			Key:         "?",
			Description: "Help",
			ShortDesc:   "Help",
		})
	}

	kbStyle := m.theme.Styles.Base.Foreground(m.theme.Colors.Foreground)
	mutedStyle := m.theme.Styles.Muted

	var sb strings.Builder
	for i, kb := range keybindings {
		sb.WriteString(mutedStyle.Render(kb.ShortDesc))
		sb.WriteString(mutedStyle.Render(": "))
		sb.WriteString(kbStyle.Render(kb.Key))

		if i < len(keybindings)-1 {
			sb.WriteString(mutedStyle.Render(" | "))
		}
	}

	return m.theme.Styles.Muted.Render(sb.String())
}

// renderAlerts take list of alerts, calculate each alert y position and render it (it it's visible). Overlay each alert on top of main [view] (bg view)
func (m *Model) renderAlerts(
	view string,
	alertStates []alerts.AlertState,
) string {
	if len(alertStates) == 0 {
		return view
	}

	for _, alert := range alertStates {
		if alert.IsVisible {
			view = overlay.PlaceOverlay(
				alert.X,
				alert.Y,
				alert.AlertView,
				view,
				false,
				overlay.WithWhitespaceChars(" "),
			)
		}
	}
	return view
}
