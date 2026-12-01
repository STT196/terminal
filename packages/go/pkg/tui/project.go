package tui

import (
	"fmt"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type projectState struct {
	selected       int
	focused        bool
	menuViewport   viewport.Model
	detailViewport viewport.Model
}

func (m model) ProjectSwitch() (model, tea.Cmd) {
	m = m.SwitchPage(projectsPage)
	m.state.project = projectState{}
	return m, nil
}

func (m model) projectViewports() model {
	p := &m.state.project
	width, height := m.widthContent, m.bodyHeight()
	p.menuViewport.Width, p.menuViewport.Height = width, height
	p.detailViewport.Width, p.detailViewport.Height = width, height
	if m.size == large {
		p.menuViewport.Width = width / 3
		p.detailViewport.Width = width - p.menuViewport.Width - 2
	} else {
		p.menuViewport.Height = min(3, len(m.projects), height/3)
		p.detailViewport.Height = height - p.menuViewport.Height
	}
	p.menuViewport.SetContent(m.getProjectsMenuContent())
	if p.selected < p.menuViewport.YOffset {
		p.menuViewport.SetYOffset(p.selected)
	} else if p.selected >= p.menuViewport.YOffset+p.menuViewport.Height {
		p.menuViewport.SetYOffset(p.selected - p.menuViewport.Height + 1)
	}
	p.detailViewport.SetContent(m.getProjectsContent(p.detailViewport.Width))
	if p.detailViewport.Height > 3 {
		p.detailViewport.Height--
	}
	p.detailViewport.SetYOffset(p.detailViewport.YOffset)
	p.detailViewport.KeyMap = modifiedKeyMap
	return m
}

func (m model) ProjectUpdate(msg tea.Msg) (model, tea.Cmd) {
	m = m.projectViewports()
	p := &m.state.project
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			if !p.focused {
				return m.AboutSwitch()
			}
			p.focused = false
			return m, nil
		case "enter":
			p.focused = len(m.projects) > 0
			return m, nil
		case "tab", "shift+tab", "up", "down", "j", "k":
			if !p.focused {
				switch key.String() {
				case "tab", "down", "j":
					p.selected = min(p.selected+1, max(0, len(m.projects)-1))
				default:
					p.selected = max(0, p.selected-1)
				}
				p.detailViewport.GotoTop()
				return m.projectViewports(), nil
			}
		}
	}
	var cmd tea.Cmd
	p.detailViewport, cmd = p.detailViewport.Update(msg)
	return m, cmd
}

func (m model) ProjectView() string {
	p := m.projectViewports().state.project
	detail := p.detailViewport.View()
	if m.bodyHeight()-p.menuViewport.Height > 3 || m.size == large && m.bodyHeight() > 3 {
		position := fmt.Sprintf("%d/%d projects  ·  %d%% scrolled", min(p.selected+1, len(m.projects)), len(m.projects), int(p.detailViewport.ScrollPercent()*100))
		detail += "\n" + m.theme.TextHighlight().Render(ansi.Truncate(position, p.detailViewport.Width, "…"))
	}
	if len(m.projects) == 0 || p.menuViewport.Height == 0 {
		return detail
	}
	if m.size == large {
		return lipgloss.JoinHorizontal(lipgloss.Top, p.menuViewport.View(), "  ", detail)
	}
	return lipgloss.JoinVertical(lipgloss.Left, p.menuViewport.View(), detail)
}
