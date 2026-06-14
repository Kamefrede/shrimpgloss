// Package tabs renders tab headers.
package tabs

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Model tracks tab selection.
type Model struct {
	Tabs   []string
	Active int

	Prev key.Binding
	Next key.Binding

	TabStyle    lipgloss.Style
	ActiveStyle lipgloss.Style

	focused bool
}

// New returns tabs.
func New(tabs []string) Model {
	return Model{
		Tabs:        tabs,
		Prev:        key.New("shift+tab", "previous tab", ebiten.KeyLeftBracket),
		Next:        key.New("tab", "next tab", ebiten.KeyRightBracket),
		TabStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		ActiveStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")).Bold(true),
		focused:     true,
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

// Update polls tab input.
func (m *Model) Update() {
	if !m.focused || len(m.Tabs) == 0 {
		return
	}
	switch {
	case m.Prev.JustPressed():
		m.Active = (m.Active - 1 + len(m.Tabs)) % len(m.Tabs)
	case m.Next.JustPressed():
		m.Active = (m.Active + 1) % len(m.Tabs)
	}
}

// View renders the tabs.
func (m Model) View() string {
	parts := make([]string, 0, len(m.Tabs))
	for i, tab := range m.Tabs {
		style := m.TabStyle
		if i == m.Active {
			style = m.ActiveStyle
		}
		parts = append(parts, style.Render(" "+tab+" "))
	}
	return strings.Join(parts, "")
}
