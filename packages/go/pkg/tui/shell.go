package tui

import (
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type clusterTickMsg time.Time

func clusterTick() tea.Cmd {
	return tea.Tick(160*time.Millisecond, func(t time.Time) tea.Msg { return clusterTickMsg(t) })
}

type shellState struct {
	active        bool
	input, notice string
}

func sectionName(p page) string {
	switch p {
	case projectsPage:
		return "projects"
	case skillsPage:
		return "skills"
	case contactPage:
		return "ingress"
	default:
		return "overview"
	}
}

func (m model) centered(s string) string {
	s = m.theme.Base().MaxWidth(m.viewportWidth).MaxHeight(m.viewportHeight).Render(s)
	return m.renderer.Place(m.viewportWidth, m.viewportHeight, lipgloss.Center, lipgloss.Center, s)
}

var palettes = [...]string{"green", "amber", "mono"}

func (m model) changePalette() model {
	m.palette = (m.palette + 1) % len(palettes)
	m.theme = m.theme.Palette(palettes[m.palette])
	return m
}

func (m model) shellUpdate(key tea.KeyMsg) (model, tea.Cmd) {
	s := &m.state.shell
	switch key.Type {
	case tea.KeyEsc:
		s.active = false
	case tea.KeyBackspace, tea.KeyCtrlH:
		r := []rune(s.input)
		if len(r) > 0 {
			s.input = string(r[:len(r)-1])
		}
	case tea.KeySpace:
		if !key.Alt && len(s.input) < 80 {
			s.input += " "
		}
	case tea.KeyRunes:
		if key.Alt {
			break
		}
		for _, r := range key.Runes {
			if len(s.input) >= 80 {
				break
			}
			if unicode.IsPrint(r) {
				s.input += string(r)
			}
		}
	case tea.KeyEnter:
		command := strings.Join(strings.Fields(strings.ToLower(s.input)), " ")
		s.input, s.notice = "", ""
		s.active = false
		switch command {
		case "whoami", "overview":
			return m.AboutSwitch()
		case "ls projects", "kubectl get pods", "projects", "sync argocd":
			return m.ProjectSwitch()
		case "cat skills", "skills":
			return m.SkillsSwitch()
		case "ingress", "contact":
			return m.ContactSwitch()
		case "play", "dungeon":
			m.state.returnPage, m.state.dungeon = m.page, newDungeon()
			return m.SwitchPage(dungeonPage), nil
		case "matrix", "sudo hire stt196":
			m.state.effect, m.state.returnPage = command, m.page
			return m.SwitchPage(effectPage), nil
		case "theme":
			return m.changePalette(), nil
		case "help", "":
			s.active = true
		default:
			s.active, s.notice = true, "Unknown command. Try help."
		}
	}
	return m, nil
}

func (m model) shellView() string {
	w := min(76, m.widthContent)
	input := m.state.shell.input
	if limit := max(1, w-7); ansi.StringWidth(input) > limit {
		input = ansi.TruncateLeft(input, ansi.StringWidth(input)-limit+1, "…")
	}
	body := m.theme.TextHighlight().Render(": ") + input + "_\n" +
		wordWrap("Enter run · Esc close", w-4) + "\n" + wordWrap(m.state.shell.notice, w-4) + "\n" +
		wordWrap("whoami · ls projects · cat skills · ingress · play · theme", w-4) + "\n" +
		wordWrap("kubectl get pods · sync argocd · help", w-4)
	return m.panel("COMMAND PALETTE", body, w, 0)
}

func (m model) effectView() string {
	var rows []string
	if m.state.effect == "matrix" {
		const symbols = "0123456789<>+=ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		for y := 0; y < min(18, m.viewportHeight-3); y++ {
			var row strings.Builder
			for x := 0; x < min(70, m.widthContent); x++ {
				if (y+m.frame*12+x*7)%13 < 4 {
					row.WriteByte(symbols[(m.frame+y*23+x*19)%len(symbols)])
				} else {
					row.WriteByte(' ')
				}
			}
			rows = append(rows, m.theme.TextBrand().Render(row.String()))
		}
	} else {
		burst := []string{"    .   *   .    ", "   *  . + .  *   ", " .  +   *   +  . "}
		rows = append(rows, m.theme.TextHighlight().Render(burst[m.frame%len(burst)]), "STT196 // HIRED!", "", m.theme.TextHighlight().Render(burst[(m.frame+1)%len(burst)]))
	}
	return strings.Join(append(rows, "Any key returns"), "\n")
}
