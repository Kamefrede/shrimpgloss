// Package scoreboard renders name/value rows for HUDs and end screens.
package scoreboard

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Row is one scoreboard row.
type Row struct {
	Name  string
	Value string
}

// Model tracks scoreboard rows.
type Model struct {
	Rows  []Row
	Width int

	NameStyle  lipgloss.Style
	ValueStyle lipgloss.Style
}

// New returns a scoreboard.
func New(width int, rows []Row) Model {
	return Model{
		Rows:       rows,
		Width:      max(width, 1),
		NameStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		ValueStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")).Bold(true),
	}
}

// View renders the rows.
func (m Model) View() string {
	lines := make([]string, 0, len(m.Rows))
	nameWidth := max(m.Width/2, 1)
	valueWidth := max(m.Width-nameWidth, 1)
	for _, row := range m.Rows {
		name := m.NameStyle.Width(nameWidth).MaxWidth(nameWidth).Render(row.Name)
		value := m.ValueStyle.Width(valueWidth).MaxWidth(valueWidth).Align(lipgloss.Right).Render(row.Value)
		lines = append(lines, name+value)
	}
	return strings.Join(lines, "\n")
}
