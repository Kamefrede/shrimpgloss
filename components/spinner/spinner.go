// Package spinner provides a time-driven spinner component.
package spinner

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Spinner frame sets.
var (
	Line = []string{"|", "/", "-", "\\"}
	Dots = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
)

// Model tracks spinner animation state.
type Model struct {
	Frames []string
	FPS    int
	Style  lipgloss.Style

	frame   int
	pending time.Duration
	last    time.Time
}

// New returns a spinner with default dots frames.
func New() Model {
	return Model{
		Frames: Dots,
		FPS:    12,
		Style:  lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd")),
	}
}

// Update advances the spinner from wall time.
func (m *Model) Update() {
	now := time.Now()
	if m.last.IsZero() {
		m.last = now
		return
	}
	m.Tick(now.Sub(m.last))
	m.last = now
}

// Tick advances the spinner by a deterministic duration.
func (m *Model) Tick(elapsed time.Duration) {
	if len(m.Frames) == 0 {
		return
	}
	fps := m.FPS
	if fps <= 0 {
		fps = 12
	}
	step := time.Second / time.Duration(fps)
	m.pending += elapsed
	for m.pending >= step {
		m.frame = (m.frame + 1) % len(m.Frames)
		m.pending -= step
	}
}

// View renders the current spinner frame.
func (m Model) View() string {
	if len(m.Frames) == 0 {
		return ""
	}
	return m.Style.Render(m.Frames[m.frame%len(m.Frames)])
}
