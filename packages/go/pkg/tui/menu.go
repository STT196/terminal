package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type menuState struct {
	lastPage page
}

func (m model) MenuSwitch() (model, tea.Cmd) {
	m.state.menu.lastPage = m.page
	return m.SwitchPage(menuPage), nil
}

func (m model) MenuUpdate(msg tea.Msg) (model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyMsg); ok && msg.Type == tea.KeyEsc {
		return m.SwitchPage(m.state.menu.lastPage), nil
	}
	return m, nil
}

func (m model) MenuView() string {
	keys := m.theme.TextHighlight().Bold(true).Render
	return m.renderer.Place(m.viewportWidth, m.viewportHeight, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Left,
			m.theme.TextBrand().Bold(true).Render("KEYBOARD SHORTCUTS"), "",
			keys("a/p/s/c")+"  Switch tabs",
			keys(": or /")+"  Commands",
			keys("t")+"       Theme",
			keys("↑/↓")+"   Navigate",
			keys("Enter")+" Open project",
			keys("PgUp/PgDn")+" Scroll",
			keys("Esc")+"   Back",
			keys("q")+"     Quit",
		))
}
