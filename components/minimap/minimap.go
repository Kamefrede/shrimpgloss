// Package minimap renders small cell maps.
package minimap

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Point is a map coordinate.
type Point struct {
	X int
	Y int
}

// Model tracks minimap cells and a player marker.
type Model struct {
	Cells  []string
	Player Point
	Seen   map[Point]bool

	WallStyle   lipgloss.Style
	FloorStyle  lipgloss.Style
	PlayerStyle lipgloss.Style
	FogStyle    lipgloss.Style
}

// New returns a minimap.
func New(cells []string) Model {
	return Model{
		Cells:       cells,
		Seen:        map[Point]bool{},
		WallStyle:   lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		FloorStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#44475a")),
		PlayerStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b")).Bold(true),
		FogStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("#20242f")),
	}
}

// SetSeen marks a cell as seen.
func (m *Model) SetSeen(x, y int, seen bool) {
	if m.Seen == nil {
		m.Seen = map[Point]bool{}
	}
	p := Point{X: x, Y: y}
	if seen {
		m.Seen[p] = true
		return
	}
	delete(m.Seen, p)
}

// View renders the minimap.
func (m Model) View() string {
	lines := make([]string, 0, len(m.Cells))
	for y, row := range m.Cells {
		var b strings.Builder
		for x, r := range row {
			p := Point{X: x, Y: y}
			if p == m.Player {
				b.WriteString(m.PlayerStyle.Render("@"))
				continue
			}
			if len(m.Seen) > 0 && !m.Seen[p] {
				b.WriteString(m.FogStyle.Render("?"))
				continue
			}
			switch r {
			case '#':
				b.WriteString(m.WallStyle.Render("#"))
			case '.', ' ':
				b.WriteString(m.FloorStyle.Render(string(r)))
			default:
				b.WriteRune(r)
			}
		}
		lines = append(lines, b.String())
	}
	return strings.Join(lines, "\n")
}
