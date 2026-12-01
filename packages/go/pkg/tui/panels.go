package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// panel draws a title into a rounded border; width is the outer cell width.
func (m model) panel(title, body string, width, height int) string {
	width = max(4, width)
	inner := width - 2
	label := ansi.Truncate("─ "+title+" ", inner, "")
	border := m.theme.Base().Foreground(m.theme.Border()).Render
	rows := []string{border("╭") + m.theme.TextBrand().Bold(true).Render(label) + border(strings.Repeat("─", inner-lipgloss.Width(label))+"╮")}
	for _, line := range strings.Split(body, "\n") {
		line = ansi.Truncate(line, width-4, "")
		rows = append(rows, border("│")+" "+line+strings.Repeat(" ", inner-1-lipgloss.Width(line))+border("│"))
	}
	for len(rows) < height-1 {
		rows = append(rows, border("│")+strings.Repeat(" ", inner)+border("│"))
	}
	return strings.Join(append(rows, border("╰"+strings.Repeat("─", inner)+"╯")), "\n")
}

func projectArchitecture(p Project) (platform, details string) {
	name := strings.ToLower(p.Name)
	switch {
	case strings.Contains(name, "gitops"):
		return "k8s", "Delivery: Argo CD renders Helm charts from Git and syncs the manifests to Kubernetes.\nRequests: Traefik Ingress routes traffic to Kubernetes services."
	case strings.Contains(name, "cloudflare"):
		return "CF Edge", "Frontend: The browser loads the menu from Pages and calls the Worker API.\nData: The Worker reads menu data from D1 and caches responses in Workers KV."
	case strings.Contains(name, "spring boot"):
		return "Linux", "Delivery: GitHub Actions tests and builds the images; Docker Compose runs them on a Linux VPS.\nRequests: Nginx serves React and proxies API requests to Spring Boot."
	case strings.Contains(name, "flask"):
		return "Linux", "Delivery: GitHub Actions runs CI and deploys Flask to a Linux VPS.\nRequests: Nginx proxies requests to Gunicorn, which runs Flask."
	case strings.Contains(name, "laravel"):
		return "Linux", "Delivery: GitHub Actions tests and deploys Laravel to a Linux VPS.\nRuntime: Apache or Nginx serves the PHP application; Laravel uses MySQL for storage."
	default:
		return "—", ""
	}
}
