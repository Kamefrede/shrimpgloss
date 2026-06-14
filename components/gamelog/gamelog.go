// Package gamelog renders a compact scrolling event log.
package gamelog

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Entry is one game log line.
type Entry struct {
	Text  string
	Style lipgloss.Style
}

// Model tracks recent log entries.
type Model struct {
	Width  int
	Height int

	Entries []Entry
	Style   lipgloss.Style
}

// New returns an empty game log.
func New(width, height int) Model {
	return Model{
		Width:  max(width, 1),
		Height: max(height, 1),
		Style:  lipgloss.NewStyle().Foreground(lipgloss.Color("#c8d3f5")),
	}
}

// Add appends a plain entry.
func (m *Model) Add(text string) {
	m.AddStyled(text, lipgloss.Style{})
}

// AddStyled appends a styled entry.
func (m *Model) AddStyled(text string, style lipgloss.Style) {
	m.Entries = append(m.Entries, Entry{Text: text, Style: style})
	if len(m.Entries) > max(m.Height*4, m.Height) {
		m.Entries = m.Entries[len(m.Entries)-m.Height*4:]
	}
}

// View renders the latest entries.
func (m Model) View() string {
	height := max(m.Height, 1)
	start := max(len(m.Entries)-height, 0)
	lines := make([]string, 0, height)
	for _, entry := range m.Entries[start:] {
		style := entry.Style
		if style.GetForeground() == nil && style.GetBackground() == nil {
			style = m.Style
		}
		lines = append(lines, style.MaxWidth(max(m.Width, 1)).Render(entry.Text))
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
