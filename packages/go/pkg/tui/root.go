package tui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/terminaldotshop/terminal/go/pkg/tui/theme"
)

type page = int
type size = int

const (
	menuPage page = iota
	splashPage
	aboutPage
	projectsPage
	contactPage

	skillsPage
	dungeonPage
	effectPage
)

const (
	undersized size = iota
	small
	medium
	large
)

type model struct {
	ready           bool
	command         []string
	switched        bool
	page            page
	state           state
	context         context.Context
	renderer        *lipgloss.Renderer
	theme           theme.Theme
	fingerprint     string
	anonymous       bool
	viewportWidth   int
	viewportHeight  int
	widthContainer  int
	heightContainer int
	widthContent    int
	size            size
	accessToken     string

	projects []Project
	skills   []string
	error    *VisibleError
	content  viewport.Model
	frame    int
	clock    time.Time
	palette  int
	slide    bool
	local    bool
}

type VisibleError struct {
	message string
}

type state struct {
	cursor cursorState

	project projectState

	menu              menuState
	shell             shellState
	dungeon           dungeonState
	contact           contactState
	effect            string
	returnPage        page
	dashboardSelected int
}

type children struct {
}

func NewModel(
	renderer *lipgloss.Renderer,
	fingerprint string,
	anonymous bool,
	clientIP *string,
	command []string,
) (tea.Model, error) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "client_ip", clientIP)

	result := model{
		command:     command,
		context:     ctx,
		page:        splashPage,
		renderer:    renderer,
		fingerprint: fingerprint,
		anonymous:   anonymous,
		theme:       theme.BasicTheme(renderer, nil),
		projects:    LoadProjects(),
		skills:      LoadSkills(),
		// Initialize with reasonable defaults for large screens
		viewportWidth:   100,
		viewportHeight:  40,
		widthContainer:  80,
		heightContainer: 30,
		widthContent:    78,
		size:            large,
		local:           clientIP == nil,
		clock:           time.Now(),
	}
	return result, nil
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.SplashInit(), clusterTick())
}

func (m model) SwitchPage(page page) model {
	m.page = page
	m.switched = true
	m.slide = m.frame > 0
	return m
}

func (m model) InitialDataLoaded() (model, tea.Cmd) {
	if len(m.command) == 0 {
		return m.AboutSwitch()
	}

	// Search projects by command
	command := strings.ToLower(m.command[0])

	for index, project := range m.projects {
		if strings.ToLower(project.Name) == command {
			m.state.project.selected = index
			return m.SwitchPage(projectsPage), nil
		}
	}

	return m.AboutSwitch()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{}

	switch msg := msg.(type) {
	case clusterTickMsg:
		m.frame++
		m.clock, m.slide = time.Time(msg), false
		return m, clusterTick()
	case VisibleError:
		m.error = &msg
	case error:
		m.error = &VisibleError{
			message: msg.Error(),
		}
	case tea.WindowSizeMsg:
		// SSH clients supply these dimensions. Bound the render allocation.
		if !m.local {
			msg.Width = min(msg.Width, 300)
			msg.Height = min(msg.Height, 120)
		}
		m.viewportWidth = msg.Width
		m.viewportHeight = msg.Height

		m.widthContainer, m.heightContainer = msg.Width, msg.Height
		switch {
		case m.viewportWidth < 20 || m.viewportHeight < 10:
			m.size = undersized
		case m.viewportWidth < 60:
			m.size = small
		case m.viewportWidth < 90:
			m.size = medium
		default:
			m.size = large
		}

		m.widthContent = max(1, m.widthContainer-2)
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if m.error != nil {
				if m.page == splashPage {
					return m, tea.Quit
				}
				m.error = nil
				return m, nil
			}
		case "ctrl+c":
			return m, tea.Quit
		}
		if m.state.shell.active {
			return m.shellUpdate(msg)
		}
		if m.page == dungeonPage {
			return m.dungeonUpdate(msg)
		}
		if m.page == effectPage {
			return m.SwitchPage(m.state.returnPage), nil
		}
		if m.page != splashPage && msg.Type == tea.KeyRunes && !msg.Alt && len(msg.Runes) > 0 && (msg.Runes[0] == ':' || msg.Runes[0] == '/') {
			m.state.shell = shellState{active: true}
			msg.Runes = msg.Runes[1:]
			return m.shellUpdate(msg)
		}
	case CursorTickMsg:
		m, cmd := m.CursorUpdate(msg)
		return m, cmd

	}

	var cmd tea.Cmd
	switch m.page {
	case menuPage:
		m, cmd = m.MenuUpdate(msg)
	case splashPage:
		m, cmd = m.SplashUpdate(msg)
	case projectsPage:
		m, cmd = m.ProjectUpdate(msg)

	case contactPage:
		m, cmd = m.ContactUpdate(msg)
	case aboutPage:
		m, cmd = m.dashboardUpdate(msg)
	}

	var headerCmd tea.Cmd
	m, headerCmd = m.HeaderUpdate(msg)
	cmds = append(cmds, headerCmd)

	if m.page == aboutPage || m.page == skillsPage || m.page == contactPage {
		m.content.Width, m.content.Height = m.widthContent, m.bodyHeight()
		m.content.KeyMap = modifiedKeyMap
		m.content.SetContent(m.getContent())
		if m.switched || (m.page == contactPage && m.state.contact.reveal) {
			m.content.GotoTop()
			m.state.contact.reveal = false
		} else if key, ok := msg.(tea.KeyMsg); !ok || m.page != aboutPage || !m.dashboardKeys() || (key.Type != tea.KeyUp && key.Type != tea.KeyDown) {
			var scrollCmd tea.Cmd
			m.content, scrollCmd = m.content.Update(msg)
			cmds = append(cmds, scrollCmd)
		}
	}

	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	if m.switched {
		m.switched = false
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	if m.size == undersized {
		return m.ResizeView()
	}
	if m.state.shell.active {
		return m.centered(m.shellView())
	}

	switch m.page {
	case splashPage:
		return m.SplashView()
	case menuPage:
		return m.MenuView()
	case dungeonPage:
		return m.centered(m.dungeonView())
	case effectPage:
		return m.centered(m.effectView())
	default:
		header := m.HeaderView()
		footer := m.FooterView()

		var content string
		if m.page == projectsPage {
			content = m.ProjectView()
		} else {
			m.content.Width, m.content.Height = m.widthContent, m.bodyHeight()
			m.content.SetContent(m.getContent())
			content = m.content.View()
		}
		if m.slide && m.size == large {
			content = m.theme.Base().MaxWidth(m.widthContent + 1).Render(" " + strings.ReplaceAll(content, "\n", "\n "))
		}
		child := lipgloss.JoinVertical(lipgloss.Left, header, content, footer)

		return m.renderer.Place(
			m.viewportWidth,
			m.viewportHeight,
			lipgloss.Center,
			lipgloss.Center,
			m.theme.Base().
				MaxWidth(m.widthContainer).
				MaxHeight(m.heightContainer).
				Render(child),
		)
	}
}

func (m model) bodyHeight() int {
	return max(1, m.heightContainer-lipgloss.Height(m.HeaderView())-lipgloss.Height(m.FooterView()))
}

func (m model) getContent() string {
	page := "unknown"
	switch m.page {
	case aboutPage:
		page = m.AboutView()

	case projectsPage:
		page = m.ProjectView()
	case skillsPage:
		page = m.SkillsView(m.widthContent)
	case contactPage:
		page = m.ContactView(m.widthContent)
	}
	return page
}

var modifiedKeyMap = viewport.KeyMap{
	PageDown: key.NewBinding(
		key.WithKeys("pgdown"),
		key.WithHelp("pgdn", "page down"),
	),
	PageUp: key.NewBinding(
		key.WithKeys("pgup"),
		key.WithHelp("pgup", "page up"),
	),
	HalfPageUp: key.NewBinding(
		key.WithKeys("ctrl+u"),
		key.WithHelp("ctrl+u", "½ page up"),
	),
	HalfPageDown: key.NewBinding(
		key.WithKeys("ctrl+d"),
		key.WithHelp("ctrl+d", "½ page down"),
	),
	Up: key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("↑", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("↓", "down"),
	),
}
