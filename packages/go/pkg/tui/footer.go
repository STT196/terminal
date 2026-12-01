package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func wordWrap(text string, width int) string {
	return ansi.Wrap(text, max(1, width), "")
}

func (m model) FooterView() string {
	hints := "↑↓ Scroll   : Commands   t Theme   ? Help   q Quit"
	if m.widthContent < 45 {
		hints = "↑↓ Scroll  : Cmd  ? Help"
	}
	if m.page == aboutPage && m.dashboardKeys() {
		hints = "↑↓ Select   ↵ Details   PgUp/PgDn Scroll   : Commands   :play Dungeon   t Theme   ? Help   q Quit"
	}
	if m.page == contactPage {
		hints = "g GitHub  l LinkedIn  y Copy  Tab Select  ↑↓ Scroll  ? Help"
	}
	if m.page == projectsPage {
		hints = "↑↓ Select   ↵ Open   Esc Back   ? Help"
		if m.state.project.focused {
			hints = "↑↓ Scroll   Esc Back   ? Help"
		}
	}
	return m.theme.TextHighlight().Width(m.widthContent).Background(m.theme.Background()).
		BorderTop(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(m.theme.Border()).
		Render(wordWrap(hints, m.widthContent))
}
