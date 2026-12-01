package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/terminaldotshop/terminal/go/pkg/tui/theme"
)

func TestConsoleShortcuts(t *testing.T) {
	renderer := lipgloss.DefaultRenderer()
	var app tea.Model = model{page: aboutPage, renderer: renderer, theme: theme.BasicTheme(renderer, nil),
		projects: []Project{{Name: "Build pipeline"}}}
	app, _ = app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, step := range []struct {
		key  tea.KeyMsg
		want page
	}{
		{tea.KeyMsg{Type: tea.KeyEnter}, aboutPage},
		{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}}, aboutPage},
		{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}}, projectsPage},
		{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}, menuPage},
		{tea.KeyMsg{Type: tea.KeyEsc}, projectsPage},
		{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}, skillsPage},
		{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}}, contactPage},
		{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}, aboutPage},
	} {
		app, _ = app.Update(step.key)
		if got := app.(model).page; got != step.want {
			t.Fatalf("key %q opened page %d, want %d", step.key, got, step.want)
		}
	}
}

func TestProjectDetailsFitTerminal(t *testing.T) {
	for _, width := range []int{32, 60, 90, 120} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			const height = 16
			renderer := lipgloss.DefaultRenderer()
			m := model{renderer: renderer, theme: theme.BasicTheme(renderer, nil), page: aboutPage,
				projects: []Project{{Name: "Build pipeline", Description: "Built the release workflow."}}}
			app, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
			app, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
			app, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
			view := app.View()
			if !strings.Contains(view, "Built the release") {
				t.Errorf("selected project details are missing from the view:\n%s", view)
			}
			if w, h := lipgloss.Size(view); w > width || h > height {
				t.Errorf("view is %dx%d, exceeds terminal %dx%d", w, h, width, height)
			}
		})
	}
}
