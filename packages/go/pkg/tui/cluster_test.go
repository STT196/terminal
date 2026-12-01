package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/terminaldotshop/terminal/go/pkg/tui/theme"
)

func clusterTestApp() tea.Model {
	r := lipgloss.DefaultRenderer()
	return model{page: aboutPage, renderer: r, theme: theme.BasicTheme(r, nil), projects: loadFallbackProjects(), skills: LoadSkills()}
}

func TestFullscreenOverview(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 32, Height: 18}, {Width: 144, Height: 43}} {
		app, _ := clusterTestApp().Update(size)
		view := app.View()
		if w, h := lipgloss.Size(view); w != size.Width || h != size.Height {
			t.Errorf("wanted %dx%d, got %dx%d", size.Width, size.Height, w, h)
		}
		if !strings.Contains(view, "FEATURED PIPELINE") || !strings.Contains(view, "? Help") {
			t.Error("overview needs its pipeline and visible controls")
		}
		if size.Width > 100 && (!strings.Contains(view, "~/overview") || !strings.Contains(view, "DEPLOYMENTS")) {
			t.Error("fullscreen overview needs a breadcrumb and deployment table")
		}
	}
}

func TestPaletteAndDungeon(t *testing.T) {
	app, _ := clusterTestApp().Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	for _, keys := range []string{":", "play"} {
		app, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keys)})
	}
	app, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	start := app.View()
	if !strings.Contains(start, "DUNGEON") {
		t.Fatal("play should launch the dungeon")
	}
	app, _ = app.Update(tea.KeyMsg{Type: tea.KeyUp})
	if app.View() != start {
		t.Error("walking into a wall should not move the player")
	}
	app, _ = app.Update(tea.KeyMsg{Type: tea.KeyRight})
	if app.View() == start {
		t.Error("the player should be able to move right")
	}
	move := func(key tea.KeyType, count int) {
		t.Helper()
		for range count {
			app, _ = app.Update(tea.KeyMsg{Type: key})
		}
	}
	move(tea.KeyDown, 2)
	move(tea.KeyRight, 14)
	move(tea.KeyDown, 2)
	move(tea.KeyRight, 2)
	if !strings.Contains(app.View(), "You escaped!") {
		t.Error("collecting the keys should unlock the exit")
	}
	app, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !strings.Contains(app.View(), "~/overview") {
		t.Error("Escape should return to the dashboard")
	}
}

func TestPaletteShowsInputInShortTerminal(t *testing.T) {
	app, _ := clusterTestApp().Update(tea.WindowSizeMsg{Width: 20, Height: 10})
	for _, r := range "/play" {
		app, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if !strings.Contains(app.View(), "play_") {
		t.Fatal("typed command must be visible in the palette")
	}
}

func TestPaletteRunsPastedCommand(t *testing.T) {
	for _, input := range []string{"play", ":play"} {
		t.Run(input, func(t *testing.T) {
			app, _ := clusterTestApp().Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			if input == "play" {
				app, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{':'}})
			}
			app, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(input), Paste: true})
			app, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if !strings.Contains(app.View(), "DUNGEON") {
				t.Fatal("pasted command should launch the dungeon on Enter")
			}
		})
	}
}
