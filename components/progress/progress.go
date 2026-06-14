// Package progress renders static progress bars.
package progress

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Model tracks progress bar state.
type Model struct {
	Width          int
	Percent        float64
	ShowPercentage bool

	Full  string
	Empty string

	FullStyle  lipgloss.Style
	EmptyStyle lipgloss.Style
}

// New returns a progress bar with the given width.
func New(width int) Model {
	return Model{
		Width:          max(width, 1),
		ShowPercentage: true,
		Full:           "█",
		Empty:          "░",
		FullStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b")),
		EmptyStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#44475a")),
	}
}

// SetPercent sets progress, clamped to 0 through 1.
func (m *Model) SetPercent(percent float64) {
	m.Percent = math.Min(math.Max(percent, 0), 1)
}

// View renders the progress bar.
func (m Model) View() string {
	width := max(m.Width, 1)
	percent := math.Min(math.Max(m.Percent, 0), 1)
	filled := int(math.Round(percent * float64(width)))
	bar := m.FullStyle.Render(strings.Repeat(m.Full, filled)) +
		m.EmptyStyle.Render(strings.Repeat(m.Empty, width-filled))
	if m.ShowPercentage {
		bar += fmt.Sprintf(" %3.0f%%", percent*100)
	}
	return bar
}
