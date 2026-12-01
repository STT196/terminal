package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var dungeonMap = [...]string{
	"#####################",
	"#....#......P.......#",
	"#....#.###########..#",
	"#..K................#",
	"#.....###...###.....#",
	"#..P....#...#...K.X.#",
	"#####################",
}

type dungeonState struct {
	x, y   int
	keys   uint8
	won    bool
	notice string
}

func newDungeon() dungeonState {
	return dungeonState{x: 1, y: 1, notice: "Find both keys and unlock the exit."}
}

func (m model) dungeonUpdate(key tea.KeyMsg) (model, tea.Cmd) {
	d := &m.state.dungeon
	x, y := d.x, d.y
	switch key.String() {
	case "esc":
		return m.SwitchPage(m.state.returnPage), nil
	case "r":
		*d = newDungeon()
		return m, nil
	case "left", "a":
		x--
	case "right", "d":
		x++
	case "up", "w":
		y--
	case "down", "s":
		y++
	default:
		return m, nil
	}
	if d.won || y < 0 || y >= len(dungeonMap) || x < 0 || x >= len(dungeonMap[y]) || dungeonMap[y][x] == '#' {
		return m, nil
	}
	switch dungeonMap[y][x] {
	case 'X':
		if d.keys != 3 {
			d.notice = "Locked. Find both keys first."
			return m, nil
		}
		d.won, d.notice = true, "You escaped! Press r to replay."
	case 'K':
		bit := dungeonKey(x)
		if d.keys&bit == 0 {
			d.keys |= bit
			d.notice = "Key collected."
		}
	case 'P':
		if y == 1 {
			d.notice = "Project room: Helm & Argo CD"
		} else {
			d.notice = "Project room: Cloudflare Menu"
		}
	}
	d.x, d.y = x, y
	return m, nil
}

func dungeonKey(x int) uint8 {
	if x < 10 {
		return 1
	}
	return 2
}

func (m model) dungeonView() string {
	d := m.state.dungeon
	var rows []string
	for y, line := range dungeonMap {
		var row strings.Builder
		for x, c := range line {
			switch {
			case x == d.x && y == d.y:
				row.WriteString(m.theme.TextBrand().Bold(true).Render("@"))
			case c == 'K' && d.keys&dungeonKey(x) != 0:
				row.WriteByte('.')
			case c == 'K' || c == 'X':
				row.WriteString(m.theme.TextHighlight().Render(string(c)))
			default:
				row.WriteRune(c)
			}
		}
		rows = append(rows, row.String())
	}
	keys := int(d.keys&1) + int(d.keys>>1)
	board := strings.Join(rows, "\n")
	legend := fmt.Sprintf("Keys: %d/2", keys)
	w := min(71, m.widthContent)
	if m.viewportWidth < len(dungeonMap[0]) {
		return "Dungeon needs 21 columns"
	}
	if m.viewportHeight < 14 || w < 25 {
		return board + "\n" + legend + " • r Reset • Esc"
	}
	if w >= 54 {
		board = lipgloss.JoinHorizontal(lipgloss.Top, board, "    ", "INVENTORY\n"+legend+"\n\n@ You   K Key\nP Room  X Exit")
	} else {
		board += "\n" + legend
	}
	return m.panel("STT196 DUNGEON / FLOOR 01", board+"\n"+wordWrap(d.notice, w-4)+"\n"+wordWrap("WASD / arrows Move · r Restart · Esc Back", w-4), w, 0)
}
