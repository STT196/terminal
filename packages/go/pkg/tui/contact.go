package tui

import (
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"rsc.io/qr"
)

var ingress = [...]struct{ route, url, key string }{
	{"/github", "https://github.com/STT196", "g"},
	{"/linkedin", "https://www.linkedin.com/in/thisara-tharinda-stt/", "l"},
}

type contactState struct {
	selected, until int
	message         string
	reveal          bool
}

type contactResult string

func (m model) ContactSwitch() (model, tea.Cmd) {
	return m.SwitchPage(contactPage), nil
}

func (m model) ContactUpdate(msg tea.Msg) (model, tea.Cmd) {
	s := &m.state.contact
	if result, ok := msg.(contactResult); ok {
		s.message, s.until = string(result), m.frame+22
		return m, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "tab":
		s.selected = 1 - s.selected
		s.reveal = true
	case "y":
		url := ingress[s.selected].url
		output := m.renderer.Output()
		s.message, s.until, s.reveal = "Copy requested (terminal clipboard)", m.frame+22, true
		return m, func() tea.Msg { output.Copy(url); return nil }
	case "g", "l":
		s.selected = 0
		if key.String() == "l" {
			s.selected = 1
		}
		url := ingress[s.selected].url
		s.message, s.until, s.reveal = "GET "+ingress[s.selected].route+" → follow link below", m.frame+22, true
		if m.local {
			return m, func() tea.Msg {
				var command *exec.Cmd
				switch runtime.GOOS {
				case "windows":
					command = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
				case "darwin":
					command = exec.Command("open", url)
				default:
					command = exec.Command("xdg-open", url)
				}
				if err := command.Run(); err != nil {
					return contactResult("Could not open browser. Follow the link below.")
				}
				return contactResult("Opened browser")
			}
		}
	}
	return m, nil
}

func (m model) ContactView(totalWidth int) string {
	w := totalWidth
	if totalWidth >= 82 {
		w = (totalWidth - 1) / 2
	}
	var cards []string
	for i, route := range ingress {
		var lines []string
		for _, line := range strings.Split(wordWrap(route.url, w-4), "\n") {
			lines = append(lines, ansi.SetHyperlink(route.url)+m.theme.TextAccent().Render(line)+ansi.SetHyperlink(""))
		}
		label := "GET " + route.route
		if i == m.state.contact.selected {
			label = "▸ " + label
		}
		lines = append(lines, "", m.theme.TextHighlight().Render(route.key+" Open   y Copy selected"))
		if i == m.state.contact.selected && m.frame < m.state.contact.until {
			lines = append(lines, wordWrap(m.state.contact.message, w-4))
		}
		cards = append(cards, m.panel(label, strings.Join(lines, "\n"), w, 7))
	}
	routes := strings.Join(cards, "\n")
	if w != totalWidth {
		routes = lipgloss.JoinHorizontal(lipgloss.Top, cards[0], " ", cards[1])
	}
	if code, err := qr.Encode(ingress[1].url, qr.L); err == nil && code.Size+12 <= totalWidth {
		style := m.renderer.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("15"))
		var rows []string
		for y := -4; y < code.Size+4; y += 2 {
			var row strings.Builder
			for x := -4; x < code.Size+4; x++ {
				if x < 0 || x >= code.Size {
					row.WriteByte(' ')
					continue
				}
				a, b := y >= 0 && y < code.Size && code.Black(x, y), y+1 >= 0 && y+1 < code.Size && code.Black(x, y+1)
				switch {
				case a && b:
					row.WriteRune('█')
				case a:
					row.WriteRune('▀')
				case b:
					row.WriteRune('▄')
				default:
					row.WriteByte(' ')
				}
			}
			rows = append(rows, style.Render(row.String()))
		}
		routes += "\n" + m.panel("LINKEDIN QR", strings.Join(rows, "\n"), totalWidth, 0)
	}
	return routes
}
