// Package timer provides a countdown timer component.
package timer

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Model tracks countdown state.
type Model struct {
	Duration time.Duration
	Running  bool
	Done     bool
	Style    lipgloss.Style

	remaining time.Duration
	last      time.Time
}

// New returns a stopped timer with the given duration.
func New(duration time.Duration) Model {
	if duration < 0 {
		duration = 0
	}
	return Model{
		Duration:  duration,
		remaining: duration,
		Style:     lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
	}
}

// Start begins or resumes the countdown.
func (m *Model) Start() {
	if m.Done {
		return
	}
	m.Running = true
	m.last = time.Now()
}

// Stop pauses the countdown.
func (m *Model) Stop() {
	m.Running = false
	m.last = time.Time{}
}

// Reset restores the original duration and stops the timer.
func (m *Model) Reset() {
	m.remaining = m.Duration
	m.Running = false
	m.Done = false
	m.last = time.Time{}
}

// Remaining returns the countdown time left.
func (m Model) Remaining() time.Duration {
	return m.remaining
}

// Update advances the timer from wall time.
func (m *Model) Update() {
	if !m.Running || m.Done {
		return
	}
	now := time.Now()
	if m.last.IsZero() {
		m.last = now
		return
	}
	m.Tick(now.Sub(m.last))
	m.last = now
}

// Tick advances the timer by a deterministic duration.
func (m *Model) Tick(elapsed time.Duration) {
	if !m.Running || m.Done {
		return
	}
	m.remaining -= elapsed
	if m.remaining <= 0 {
		m.remaining = 0
		m.Running = false
		m.Done = true
	}
}

// View renders the remaining time.
func (m Model) View() string {
	return m.Style.Render(formatDuration(m.remaining))
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Round(time.Second) / time.Second)
	hours := total / 3600
	minutes := total / 60 % 60
	seconds := total % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
