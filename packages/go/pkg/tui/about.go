package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m model) AboutSwitch() (model, tea.Cmd) {
	return m.SwitchPage(aboutPage), nil
}

func (m model) dashboardKeys() bool { return m.size == large && len(m.projects) > 0 }

func (m model) dashboardUpdate(msg tea.Msg) (model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok || !m.dashboardKeys() {
		return m, nil
	}
	switch k.String() {
	case "up":
		m.state.dashboardSelected = max(0, m.state.dashboardSelected-1)
	case "down":
		m.state.dashboardSelected = min(len(m.projects)-1, m.state.dashboardSelected+1)
	case "enter":
		m, _ = m.ProjectSwitch()
		m.state.project.selected = m.state.dashboardSelected
		m.state.project.focused = true
	}
	return m, nil
}

func (m model) AboutView() string {
	w := m.widthContent
	wide := w >= 74
	left, right := w, w
	if wide {
		left = max(31, w/3)
		right = w - left - 1
	}
	highlight := m.theme.TextAccent().Bold(true).Render
	profile := highlight(wordWrap("Thisara Tharinda Samarasinghe", left-4)) + "\n" + wordWrap("DevOps & Cloud Engineer", left-4)
	if lipgloss.Width(consoleArt) <= left-4 {
		profile += "\n\n" + m.LogoView()
	}
	stack := wordWrap("Containers  Docker · Kubernetes\nDelivery    Helm · Argo CD\nCloud       AWS · Cloudflare", left-4)
	identity := m.panel("IDENTITY", profile, left, 0) + "\n" + m.panel("STACK", stack, left, 0)

	featured := "No deployments configured"
	var rows []string
	if len(m.projects) > 0 {
		p := m.projects[0]
		_, details := projectArchitecture(p)
		featured = highlight(wordWrap(p.Name, w-4))
		if details != "" {
			featured += "\n" + wordWrap(details, w-4)
		}
		for i, p := range m.projects {
			platform, _ := projectArchitecture(p)
			if i == m.state.dashboardSelected && m.dashboardKeys() {
				rows = append(rows, m.theme.TextBrand().Background(m.theme.Background()).Width(right-4).Render("▸ "+ansi.Truncate(p.Name, right-17, "…")+"  "+platform))
			} else {
				rows = append(rows, "  "+ansi.Truncate(p.Name, right-17, "…")+"  "+platform)
			}
		}
	}
	top := m.panel("FEATURED PIPELINE", featured, w, 0)
	deployments := m.panel("DEPLOYMENTS", strings.Join(rows, "\n"), right, 0)
	lower := identity + "\n" + deployments
	if wide {
		remaining := m.bodyHeight() - lipgloss.Height(top) - 6
		deployments = m.panel("DEPLOYMENTS", strings.Join(rows, "\n"), right, max(remaining, lipgloss.Height(identity)))
		lower = lipgloss.JoinHorizontal(lipgloss.Top, identity, " ", deployments)
	}
	experience := highlight(wordWrap("CodeFlow · Web Application Developer · 2025–2026", w-4)) + "\n" +
		wordWrap("Built Laravel and WordPress applications, provisioned Linux VPS hosting, and automated tests, builds, and zero-downtime deployments. Managed cPanel/Plesk hosting, backups, and troubleshooting.", w-4) + "\n\n" +
		highlight(wordWrap("University of Colombo, Faculty of Technology · 2021–2025", w-4)) + "\n" +
		wordWrap("Bachelor of Information and Communication Technology (Honours)", w-4)
	return top + "\n" + lower + "\n" + m.panel("EXPERIENCE / EDUCATION", experience, w, 0)
}
