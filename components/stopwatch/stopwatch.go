// Package stopwatch provides a count-up timer component.
package stopwatch

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Model tracks elapsed stopwatch time.
type Model struct {
	Running bool
	Style   lipgloss.Style

	elapsed time.Duration
	last    time.Time
}

// New returns a stopped stopwatch.
func New() Model {
	return Model{
		Style: lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
	}
}

// Start begins or resumes counting.
func (m *Model) Start() {
	m.Running = true
	m.last = time.Now()
}

// Stop pauses counting.
func (m *Model) Stop() {
	m.Running = false
	m.last = time.Time{}
}

// Reset clears elapsed time and stops the stopwatch.
func (m *Model) Reset() {
	m.elapsed = 0
	m.Running = false
	m.last = time.Time{}
}

// Elapsed returns the counted duration.
func (m Model) Elapsed() time.Duration {
	return m.elapsed
}

// Update advances the stopwatch from wall time.
func (m *Model) Update() {
	if !m.Running {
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

// Tick advances the stopwatch by a deterministic duration.
func (m *Model) Tick(elapsed time.Duration) {
	if m.Running {
		m.elapsed += elapsed
	}
}

// View renders elapsed time.
func (m Model) View() string {
	return m.Style.Render(formatDuration(m.elapsed))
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
