// Package menu renders focused command menus.
package menu

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Item is one menu command.
type Item struct {
	Label    string
	Disabled bool
}

// Model tracks menu selection.
type Model struct {
	Items  []Item
	Cursor int
	Width  int

	Up     key.Binding
	Down   key.Binding
	Choose key.Binding

	ItemStyle     lipgloss.Style
	SelectedStyle lipgloss.Style
	DisabledStyle lipgloss.Style

	focused bool
	chosen  bool
}

// New returns a focused menu.
func New(width int, items []Item) Model {
	return Model{
		Items:         items,
		Width:         max(width, 1),
		Up:            key.New("↑/k", "up", ebiten.KeyUp, ebiten.KeyK),
		Down:          key.New("↓/j", "down", ebiten.KeyDown, ebiten.KeyJ),
		Choose:        key.New("enter", "choose", ebiten.KeyEnter, ebiten.KeyNumpadEnter),
		ItemStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		SelectedStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")),
		DisabledStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		focused:       true,
	}
}

// SetFocus sets whether Update polls input.
func (m *Model) SetFocus(focused bool) {
	m.focused = focused
}

// Focused reports whether Update polls input.
func (m Model) Focused() bool {
	return m.focused
}

// Update polls menu input.
func (m *Model) Update() {
	m.chosen = false
	if !m.focused || len(m.Items) == 0 {
		return
	}
	switch {
	case m.Up.Repeated():
		m.move(-1)
	case m.Down.Repeated():
		m.move(1)
	case m.Choose.JustPressed() && !m.Items[m.Cursor].Disabled:
		m.chosen = true
	}
}

// Chosen reports whether the current item was chosen this update.
func (m Model) Chosen() bool {
	return m.chosen
}

// Selected returns the selected item.
func (m Model) Selected() (Item, bool) {
	if len(m.Items) == 0 || m.Cursor < 0 || m.Cursor >= len(m.Items) {
		return Item{}, false
	}
	return m.Items[m.Cursor], true
}

// View renders the menu.
func (m Model) View() string {
	lines := make([]string, 0, len(m.Items))
	for i, item := range m.Items {
		line := m.ItemStyle.Render(item.Label)
		if item.Disabled {
			line = m.DisabledStyle.Render(item.Label)
		}
		if i == m.Cursor {
			line = m.SelectedStyle.Width(m.Width).Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (m *Model) move(delta int) {
	if len(m.Items) == 0 {
		return
	}
	for range len(m.Items) {
		m.Cursor = (m.Cursor + delta + len(m.Items)) % len(m.Items)
		if !m.Items[m.Cursor].Disabled {
			return
		}
	}
}
