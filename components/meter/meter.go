// Package meter renders labeled game resource bars.
package meter

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Model tracks one resource meter, such as HP or stamina.
type Model struct {
	Label string
	Value int
	Max   int
	Width int

	Full  string
	Empty string

	LabelStyle lipgloss.Style
	FullStyle  lipgloss.Style
	EmptyStyle lipgloss.Style
	ValueStyle lipgloss.Style
}

// New returns a meter with restrained game-HUD defaults.
func New(label string, maxValue, width int) Model {
	return Model{
		Label:      label,
		Max:        max(maxValue, 1),
		Value:      max(maxValue, 1),
		Width:      max(width, 1),
		Full:       "█",
		Empty:      "░",
		LabelStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		FullStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b")),
		EmptyStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#44475a")),
		ValueStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
	}
}

// Set sets the current and maximum values.
func (m *Model) Set(value, maxValue int) {
	m.Max = max(maxValue, 1)
	m.Value = min(max(value, 0), m.Max)
}

// Percent returns the filled fraction from 0 to 1.
func (m Model) Percent() float64 {
	if m.Max <= 0 {
		return 0
	}
	return math.Min(math.Max(float64(m.Value)/float64(m.Max), 0), 1)
}

// View renders the meter.
func (m Model) View() string {
	width := max(m.Width, 1)
	filled := int(math.Round(m.Percent() * float64(width)))
	bar := m.FullStyle.Render(strings.Repeat(m.Full, filled)) +
		m.EmptyStyle.Render(strings.Repeat(m.Empty, width-filled))
	value := m.ValueStyle.Render(fmt.Sprintf(" %d/%d", min(max(m.Value, 0), max(m.Max, 1)), max(m.Max, 1)))
	if m.Label == "" {
		return bar + value
	}
	return m.LabelStyle.Render(m.Label+" ") + bar + value
}
