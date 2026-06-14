// Package paginator provides page state and rendering helpers.
package paginator

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Model tracks a page index and optionally polls left/right keys.
type Model struct {
	Page        int
	Pages       int
	Prev        key.Binding
	Next        key.Binding
	ActiveDot   string
	InactiveDot string
	Style       lipgloss.Style

	focused bool
}

// New returns a paginator with default left/right bindings.
func New(pages int) Model {
	m := Model{
		Pages:       max(pages, 1),
		Prev:        key.New("←/h", "prev", ebiten.KeyLeft, ebiten.KeyH),
		Next:        key.New("→/l", "next", ebiten.KeyRight, ebiten.KeyL),
		ActiveDot:   "●",
		InactiveDot: "○",
		Style:       lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd")),
	}
	m.focused = true
	m.SetPage(0)
	return m
}

// SetFocus sets whether Update polls input.
func (m *Model) SetFocus(focused bool) {
	m.focused = focused
}

// Focused reports whether Update polls input.
func (m Model) Focused() bool {
	return m.focused
}

// SetPages updates the number of pages and clamps the current page.
func (m *Model) SetPages(pages int) {
	m.Pages = max(pages, 1)
	m.SetPage(m.Page)
}

// SetPage moves to page, clamped to the available range.
func (m *Model) SetPage(page int) {
	m.Page = min(max(page, 0), m.Pages-1)
}

// NextPage advances one page.
func (m *Model) NextPage() {
	m.SetPage(m.Page + 1)
}

// PrevPage moves back one page.
func (m *Model) PrevPage() {
	m.SetPage(m.Page - 1)
}

// Update polls the configured key bindings when focused.
func (m *Model) Update() {
	if !m.focused {
		return
	}
	if m.Prev.Repeated() {
		m.PrevPage()
	}
	if m.Next.Repeated() {
		m.NextPage()
	}
}

// View renders page dots.
func (m Model) View() string {
	if m.Pages <= 0 {
		return ""
	}

	dots := make([]string, m.Pages)
	for i := range m.Pages {
		if i == m.Page {
			dots[i] = m.ActiveDot
		} else {
			dots[i] = m.InactiveDot
		}
	}
	return m.Style.Render(strings.Join(dots, " "))
}
