// Package tooltip renders small contextual panels.
package tooltip

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Model tracks tooltip content.
type Model struct {
	Title string
	Body  []string
	Width int

	BorderStyle lipgloss.Style
	TitleStyle  lipgloss.Style
	BodyStyle   lipgloss.Style
}

// New returns a tooltip.
func New(width int) Model {
	return Model{
		Width:       max(width, 1),
		BorderStyle: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#6272a4")),
		TitleStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#f1fa8c")).Bold(true),
		BodyStyle:   lipgloss.NewStyle().Foreground(lipgloss.Color("#c8d3f5")),
	}
}

// View renders the tooltip.
func (m Model) View() string {
	lines := make([]string, 0, len(m.Body)+1)
	if m.Title != "" {
		lines = append(lines, m.TitleStyle.MaxWidth(m.Width).Render(m.Title))
	}
	for _, line := range m.Body {
		lines = append(lines, m.BodyStyle.MaxWidth(m.Width).Render(line))
	}
	return m.BorderStyle.Width(max(m.Width, 1)).Render(strings.Join(lines, "\n"))
}
