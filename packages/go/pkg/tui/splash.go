package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const bootWordmark = ` ### ########  ##  #### ####
#     ##  ##  ###  #  # #
 ##   ##  ##   ##  #### ####
   #  ##  ##   ##     # #  #
###   ##  ##  #### #### ####
>_ =========================`

// Show the welcome screen before opening the portfolio.
func (m model) SplashInit() tea.Cmd {
	return tea.Batch(
		m.CursorInit(),
		func() tea.Msg { return tea.DisableMouse() },
	)
}

func (m model) SplashUpdate(msg tea.Msg) (model, tea.Cmd) {
	if m.error != nil {
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Type == tea.KeyEnter {
			return m.InitialDataLoaded()
		}
	}
	return m, nil
}

func (m model) SplashView() string {
	if m.error != nil {
		return m.centered(m.theme.TextError().Render(wordWrap(m.error.message, m.widthContent)) + "\nEsc to quit")
	}
	art := strings.Split(bootWordmark, "\n")
	if m.widthContent < lipgloss.Width(bootWordmark) || m.viewportHeight < 16 {
		art = []string{"STT196 / OPS CONSOLE"}
	}
	var rows []string
	for i, line := range art {
		if i <= m.frame {
			rows = append(rows, m.theme.TextBrand().Bold(true).Render(line))
		} else {
			rows = append(rows, "")
		}
	}
	rows = append(rows, "")
	for i, line := range []string{"loading profile", fmt.Sprintf("mounting projects (%d)", len(m.projects)), "syncing skills"} {
		characters := (m.frame - len(art) - i*4 + 1) * 6
		text := ""
		if characters > 0 {
			text = m.theme.TextBrand().Render("[OK] ") + line[:min(characters, len(line))]
		}
		rows = append(rows, text)
	}
	progress := min(100, m.frame*5)
	length := min(24, max(8, m.widthContent-6))
	filled := length * progress / 100
	rows = append(rows, m.theme.TextBrand().Render(strings.Repeat("━", filled))+strings.Repeat("░", length-filled)+fmt.Sprintf(" %3d%%", progress))
	hint := "Enter to skip"
	if progress == 100 {
		hint = "Enter to continue"
	}
	rows = append(rows, m.theme.TextHighlight().Render(hint))
	return m.centered(strings.Join(rows, "\n"))
}
