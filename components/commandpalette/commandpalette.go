// Package commandpalette renders a filterable command picker.
package commandpalette

import (
	"image"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
	"kamefrede.xyz/shrimpgloss/components/textinput"
)

// Command is one palette command.
type Command struct {
	Title       string
	Description string
}

// Model tracks command filtering and selection.
type Model struct {
	Commands []Command
	Filter   textinput.Model
	Cursor   int
	Height   int

	Up     key.Binding
	Down   key.Binding
	Choose key.Binding
	Close  key.Binding

	TitleStyle       lipgloss.Style
	DescriptionStyle lipgloss.Style
	SelectedStyle    lipgloss.Style

	focused bool
	chosen  bool
}

// New returns a command palette.
func New(width, height int, commands []Command) Model {
	filter := textinput.New(max(width-2, 1))
	filter.Prompt = "> "
	filter.SetFocus(true)
	return Model{
		Commands:         commands,
		Filter:           filter,
		Height:           max(height, 1),
		Up:               key.New("↑/k", "up", ebiten.KeyUp, ebiten.KeyK),
		Down:             key.New("↓/j", "down", ebiten.KeyDown, ebiten.KeyJ),
		Choose:           key.New("enter", "choose", ebiten.KeyEnter, ebiten.KeyNumpadEnter),
		Close:            key.New("esc", "close", ebiten.KeyEscape),
		TitleStyle:       lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		DescriptionStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		SelectedStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")),
		focused:          true,
	}
}

// SetFocus sets whether Update polls input.
func (m *Model) SetFocus(focused bool) {
	m.focused = focused
	m.Filter.SetFocus(focused)
}

// Focused reports whether Update polls input.
func (m Model) Focused() bool {
	return m.focused
}

// Update polls palette input.
func (m *Model) Update(bounds image.Rectangle) error {
	m.chosen = false
	if !m.focused {
		return nil
	}
	if err := m.Filter.Update(bounds); err != nil {
		return err
	}
	items := m.filtered()
	switch {
	case m.Up.Repeated():
		m.Cursor = max(m.Cursor-1, 0)
	case m.Down.Repeated():
		m.Cursor = min(m.Cursor+1, max(len(items)-1, 0))
	case m.Choose.JustPressed() && len(items) > 0:
		m.chosen = true
	}
	m.Cursor = min(max(m.Cursor, 0), max(len(items)-1, 0))
	return nil
}

// Chosen reports whether a command was selected this update.
func (m Model) Chosen() bool {
	return m.chosen
}

// Selected returns the selected filtered command.
func (m Model) Selected() (Command, bool) {
	items := m.filtered()
	if len(items) == 0 || m.Cursor < 0 || m.Cursor >= len(items) {
		return Command{}, false
	}
	return items[m.Cursor], true
}

// View renders the palette.
func (m Model) View() string {
	items := m.filtered()
	lines := []string{m.Filter.View()}
	for i, command := range items[:min(len(items), max(m.Height, 1))] {
		line := m.TitleStyle.Render(command.Title)
		if command.Description != "" {
			line += m.DescriptionStyle.Render(" " + command.Description)
		}
		if i == m.Cursor {
			line = m.SelectedStyle.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (m Model) filtered() []Command {
	query := strings.ToLower(strings.TrimSpace(m.Filter.Text()))
	if query == "" {
		return m.Commands
	}
	out := make([]Command, 0, len(m.Commands))
	for _, command := range m.Commands {
		title := strings.ToLower(command.Title)
		desc := strings.ToLower(command.Description)
		if strings.Contains(title, query) || strings.Contains(desc, query) {
			out = append(out, command)
		}
	}
	return out
}
