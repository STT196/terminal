package tui

import (
	"embed"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/terminaldotshop/terminal/go/pkg/resource"
)

//go:embed projects.json
var fallbackProjectsData embed.FS

type Project struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Year         string `json:"year"`
	Technologies string `json:"technologies"`
	Description  string `json:"description"`
	Order        *int   `json:"order,omitempty"`
}

type projectsResponse struct {
	Data []Project `json:"data"`
}

var projectHTTPClient = &http.Client{Timeout: 3 * time.Second}

// LoadProjects keeps the bundled Laravel project visible if the configured source omits it.
func LoadProjects() []Project {
	projects := loadConfiguredProjects()
	for _, project := range projects {
		if strings.Contains(strings.ToLower(project.Name), "laravel") {
			return projects
		}
	}
	for _, project := range loadFallbackProjects() {
		if strings.Contains(strings.ToLower(project.Name), "laravel") {
			return append(projects, project)
		}
	}
	return projects
}

func loadConfiguredProjects() []Project {
	// 1. Try the API first
	apiURL := resource.Resource.Api.Url + "/project"
	resp, err := projectHTTPClient.Get(apiURL)
	if err == nil {
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err == nil && resp.StatusCode == http.StatusOK {
			var result projectsResponse
			if err := json.Unmarshal(body, &result); err == nil && len(result.Data) > 0 {
				return result.Data
			}
		}
	}

	// 2. Try external file (configurable via PROJECTS_FILE env var)
	projectsFile := os.Getenv("PROJECTS_FILE")
	if projectsFile == "" {
		projectsFile = "/data/projects.json"
	}
	if data, err := os.ReadFile(projectsFile); err == nil {
		var p []Project
		if err := json.Unmarshal(data, &p); err == nil && len(p) > 0 {
			return p
		}
	}

	// 3. Fall back to embedded projects.json
	return loadFallbackProjects()
}

func loadFallbackProjects() []Project {
	data, err := fallbackProjectsData.ReadFile("projects.json")
	if err != nil {
		return []Project{}
	}
	var p []Project
	if err := json.Unmarshal(data, &p); err != nil {
		return []Project{}
	}
	return p
}

func (m model) getProjectsContent(totalWidth int) string {
	if len(m.projects) == 0 {
		return "No projects available"
	}

	project := m.projects[m.state.project.selected]

	lines := []string{m.theme.TextBrand().Bold(true).Render(wordWrap(project.Name, totalWidth))}
	if _, details := projectArchitecture(project); details != "" {
		lines = append(lines, m.panel("ARCHITECTURE", wordWrap(details, totalWidth-4), totalWidth, 0))
	}
	if project.Year != "" {
		lines = append(lines, project.Year)
	}
	if project.Technologies != "" {
		tags := strings.Split(project.Technologies, ",")
		for i, tag := range tags {
			tags[i] = "[" + strings.TrimSpace(tag) + "]"
		}
		lines = append(lines, m.theme.TextHighlight().Render(wordWrap(strings.Join(tags, " "), totalWidth)))
	}
	for _, line := range strings.Split(project.Description, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, "", m.theme.TextBody().Render(wordWrap(line, totalWidth)))
		}
	}
	return strings.Join(lines, "\n")
}

func (m model) getProjectsMenuContent() string {
	width := m.state.project.menuViewport.Width
	lines := make([]string, 0, len(m.projects))
	for i, p := range m.projects {
		label := ansi.Truncate(strings.Join(strings.Fields(p.Name), " "), max(0, width-2), "…")
		if i == m.state.project.selected {
			lines = append(lines, m.theme.TextBrand().Width(width).Background(m.theme.Background()).Bold(true).Render("> "+label))
		} else {
			lines = append(lines, m.theme.TextBody().Render("  "+label))
		}
	}
	return strings.Join(lines, "\n")
}
