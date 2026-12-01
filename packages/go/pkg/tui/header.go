package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m model) HeaderUpdate(msg tea.Msg) (model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "a":
			return m.AboutSwitch()
		case "p":
			return m.ProjectSwitch()
		case "s":
			return m.SkillsSwitch()
		case "c":
			return m.ContactSwitch()
		case "?", "m":
			if m.page != menuPage {
				return m.MenuSwitch()
			}
		case "q":
			return m, tea.Quit
		case "t":
			return m.changePalette(), nil
		}
	}
	return m, nil
}

func (m model) HeaderView() string {
	tabs := []string{"a Overview", "p Projects", "s Skills", "c Contact"}
	if m.widthContent < 22 {
		tabs = []string{"a Home", "p Work", "s Skills", "c Contact"}
	}
	for i, p := range []page{aboutPage, projectsPage, skillsPage, contactPage} {
		if m.page == p {
			tabs[i] = m.theme.TextBrand().Bold(true).Underline(true).Render(tabs[i])
		} else {
			tabs[i] = m.theme.TextBody().Render(tabs[i])
		}
	}
	nav := strings.Join(tabs, "  ")
	if m.widthContent < 46 {
		nav = strings.Join(tabs[:2], " ") + "\n" + strings.Join(tabs[2:], " ")
	}
	path := "stt196@ops-console:~/" + sectionName(m.page) + "$"
	if m.widthContent < 37 {
		path = "~/" + sectionName(m.page) + "$"
	}
	if m.widthContent > 60 && !m.clock.IsZero() {
		path += "   " + m.clock.Format("15:04:05")
	}
	return m.theme.Base().Width(m.widthContent).Background(m.theme.Background()).
		BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(m.theme.Border()).
		Render(m.theme.TextBrand().Bold(true).Render(path) + "\n" + nav)
}
