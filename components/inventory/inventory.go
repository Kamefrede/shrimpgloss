// Package inventory renders selectable item lists.
package inventory

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Rarity describes item styling.
type Rarity int

// Item rarities.
const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
)

// Item is one inventory entry.
type Item struct {
	Name     string
	Count    int
	Rarity   Rarity
	Equipped bool
}

// Model tracks inventory rows.
type Model struct {
	Items  []Item
	Cursor int
	Width  int
	Height int

	SelectedStyle lipgloss.Style
	MutedStyle    lipgloss.Style
}

// New returns an inventory.
func New(width, height int, items []Item) Model {
	return Model{
		Items:         items,
		Width:         max(width, 1),
		Height:        max(height, 1),
		SelectedStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")),
		MutedStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
	}
}

// View renders visible inventory rows.
func (m Model) View() string {
	lines := make([]string, 0, max(m.Height, 1))
	start := 0
	if m.Cursor >= m.Height {
		start = m.Cursor - m.Height + 1
	}
	end := min(start+max(m.Height, 1), len(m.Items))
	for i := start; i < end; i++ {
		item := m.Items[i]
		line := m.itemStyle(item.Rarity).Render(item.Name)
		if item.Count > 1 {
			line += m.MutedStyle.Render(fmt.Sprintf(" x%d", item.Count))
		}
		if item.Equipped {
			line += m.MutedStyle.Render(" *")
		}
		line = lipgloss.NewStyle().MaxWidth(m.Width).Render(line)
		if i == m.Cursor {
			line = m.SelectedStyle.Width(m.Width).Render(line)
		}
		lines = append(lines, line)
	}
	for len(lines) < max(m.Height, 1) {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (m Model) itemStyle(rarity Rarity) lipgloss.Style {
	switch rarity {
	case Uncommon:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b"))
	case Rare:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd"))
	case Epic:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#bd93f9"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2"))
	}
}
