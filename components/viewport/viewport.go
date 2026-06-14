// Package viewport renders scrollable ANSI text.
package viewport

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Model tracks viewport content and scroll offsets.
type Model struct {
	Width  int
	Height int

	XOffset int
	YOffset int

	Up       key.Binding
	Down     key.Binding
	Left     key.Binding
	Right    key.Binding
	PageUp   key.Binding
	PageDown key.Binding

	Style lipgloss.Style

	content string
	lines   []string
	focused bool
}

// New returns a focused viewport.
func New(width, height int) Model {
	return Model{
		Width:    max(width, 1),
		Height:   max(height, 1),
		Up:       key.New("↑/k", "up", ebiten.KeyUp, ebiten.KeyK),
		Down:     key.New("↓/j", "down", ebiten.KeyDown, ebiten.KeyJ),
		Left:     key.New("←/h", "left", ebiten.KeyLeft, ebiten.KeyH),
		Right:    key.New("→/l", "right", ebiten.KeyRight, ebiten.KeyL),
		PageUp:   key.New("pgup", "page up", ebiten.KeyPageUp),
		PageDown: key.New("pgdn", "page down", ebiten.KeyPageDown),
		Style:    lipgloss.NewStyle(),
		focused:  true,
	}
}

// SetFocus sets whether Update polls input.
func (m *Model) SetFocus(focused bool) {
	m.focused = focused
}

// Focused reports whether Update polls input.
func (m Model) Focused() bool {
	return m.focused
}

// SetSize updates viewport dimensions and clamps offsets.
func (m *Model) SetSize(width, height int) {
	m.Width = max(width, 1)
	m.Height = max(height, 1)
	m.clampOffsets()
}

// SetContent replaces the viewport content.
func (m *Model) SetContent(content string) {
	m.content = content
	m.lines = strings.Split(content, "\n")
	m.clampOffsets()
}

// Content returns the full viewport content.
func (m Model) Content() string {
	return m.content
}

// LineCount returns the number of content lines.
func (m Model) LineCount() int {
	return len(m.lines)
}

// ScrollDown scrolls by n rows.
func (m *Model) ScrollDown(n int) {
	m.YOffset += n
	m.clampOffsets()
}

// ScrollUp scrolls by n rows.
func (m *Model) ScrollUp(n int) {
	m.ScrollDown(-n)
}

// ScrollRight scrolls by n columns.
func (m *Model) ScrollRight(n int) {
	m.XOffset += n
	m.clampOffsets()
}

// ScrollLeft scrolls by n columns.
func (m *Model) ScrollLeft(n int) {
	m.ScrollRight(-n)
}

// Update polls configured key bindings when focused.
func (m *Model) Update() {
	if !m.focused {
		return
	}
	switch {
	case m.Up.Repeated():
		m.ScrollUp(1)
	case m.Down.Repeated():
		m.ScrollDown(1)
	case m.Left.Repeated():
		m.ScrollLeft(1)
	case m.Right.Repeated():
		m.ScrollRight(1)
	case m.PageUp.Repeated():
		m.ScrollUp(m.Height)
	case m.PageDown.Repeated():
		m.ScrollDown(m.Height)
	}
}

// View renders the visible content.
func (m Model) View() string {
	if m.Width <= 0 || m.Height <= 0 {
		return ""
	}

	out := make([]string, 0, m.Height)
	for y := range m.Height {
		idx := m.YOffset + y
		if idx >= len(m.lines) {
			out = append(out, "")
			continue
		}
		out = append(out, ansi.GraphemeWidth.Cut(m.lines[idx], m.XOffset, m.XOffset+m.Width))
	}
	return m.Style.Render(strings.Join(out, "\n"))
}

func (m *Model) clampOffsets() {
	m.XOffset = max(m.XOffset, 0)
	m.YOffset = min(max(m.YOffset, 0), max(len(m.lines)-m.Height, 0))
}
