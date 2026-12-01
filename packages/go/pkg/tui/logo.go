package tui

import "github.com/charmbracelet/lipgloss"

const consoleArt = `      o----->----o
     /            \
o---o---[STT196]---o---o
     \            /
      o----->----o`

func (m model) LogoView() string {
	if m.widthContent >= lipgloss.Width(consoleArt) && m.viewportHeight >= lipgloss.Height(consoleArt)+4 {
		return m.theme.TextBrand().Render(consoleArt)
	}
	return m.theme.TextAccent().Bold(true).Render("STT196") + m.CursorView()
}
