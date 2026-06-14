// Package cooldown renders ability readiness timers.
package cooldown

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Model tracks a cooldown.
type Model struct {
	Label     string
	Duration  time.Duration
	Remaining time.Duration
	Width     int

	ReadyStyle lipgloss.Style
	CoolStyle  lipgloss.Style
	EmptyStyle lipgloss.Style
}

// New returns a cooldown.
func New(label string, duration time.Duration, width int) Model {
	return Model{
		Label:      label,
		Duration:   maxDuration(duration, time.Second),
		Width:      max(width, 1),
		ReadyStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b")),
		CoolStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#ffb86c")),
		EmptyStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#44475a")),
	}
}

// Trigger starts the cooldown.
func (m *Model) Trigger() {
	m.Remaining = m.Duration
}

// Update advances the cooldown by dt.
func (m *Model) Update(dt time.Duration) {
	m.Remaining -= dt
	if m.Remaining < 0 {
		m.Remaining = 0
	}
}

// Ready reports whether the ability can be used.
func (m Model) Ready() bool {
	return m.Remaining <= 0
}

// View renders the cooldown.
func (m Model) View() string {
	width := max(m.Width, 1)
	if m.Ready() {
		return m.ReadyStyle.Render(m.Label + " ready " + strings.Repeat("█", width))
	}
	percent := 1 - math.Min(math.Max(float64(m.Remaining)/float64(maxDuration(m.Duration, time.Second)), 0), 1)
	filled := int(math.Round(percent * float64(width)))
	bar := m.CoolStyle.Render(strings.Repeat("█", filled)) +
		m.EmptyStyle.Render(strings.Repeat("░", width-filled))
	return fmt.Sprintf("%s %s %.1fs", m.Label, bar, m.Remaining.Seconds())
}

func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
