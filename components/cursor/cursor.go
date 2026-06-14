// Package cursor renders view-level cursors for text components.
package cursor

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Shape describes the cursor rendering style.
type Shape int

// Cursor shapes.
const (
	Block Shape = iota
	Bar
	Underline
)

// Model tracks cursor focus and blink state.
type Model struct {
	Shape Shape
	Blink bool

	Style lipgloss.Style

	focused bool
	visible bool
	pending time.Duration
	last    time.Time
}

// New returns a focused block cursor.
func New() Model {
	return Model{
		Shape:   Block,
		Blink:   true,
		Style:   lipgloss.NewStyle().Reverse(true),
		focused: true,
		visible: true,
	}
}

// SetFocus sets whether the cursor should be visible.
func (m *Model) SetFocus(focused bool) {
	m.focused = focused
	if focused {
		m.visible = true
		m.pending = 0
		m.last = time.Now()
	}
}

// Focused reports whether the cursor is focused.
func (m Model) Focused() bool {
	return m.focused
}

// Update advances blink state from wall time.
func (m *Model) Update() {
	now := time.Now()
	if m.last.IsZero() {
		m.last = now
		return
	}
	m.Tick(now.Sub(m.last))
	m.last = now
}

// Tick advances blink state by a deterministic duration.
func (m *Model) Tick(elapsed time.Duration) {
	if !m.Blink || !m.focused {
		m.visible = m.focused
		return
	}
	m.pending += elapsed
	for m.pending >= 500*time.Millisecond {
		m.visible = !m.visible
		m.pending -= 500 * time.Millisecond
	}
}

// View renders content with the cursor style.
func (m Model) View(content string) string {
	if content == "" {
		content = " "
	}
	if !m.focused || !m.visible {
		return content
	}
	switch m.Shape {
	case Bar:
		return m.Style.Render("▏") + content
	case Underline:
		return lipgloss.NewStyle().Underline(true).Inherit(m.Style).Render(content)
	default:
		return m.Style.Render(content)
	}
}
