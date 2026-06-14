// Package choice renders small action prompts.
package choice

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Model tracks a prompt with a few choices.
type Model struct {
	Prompt  string
	Choices []string
	Cursor  int

	Left   key.Binding
	Right  key.Binding
	Choose key.Binding

	PromptStyle   lipgloss.Style
	ChoiceStyle   lipgloss.Style
	SelectedStyle lipgloss.Style

	focused bool
	chosen  bool
}

// New returns a focused choice prompt.
func New(prompt string, choices []string) Model {
	return Model{
		Prompt:        prompt,
		Choices:       choices,
		Left:          key.New("←/h", "left", ebiten.KeyLeft, ebiten.KeyH),
		Right:         key.New("→/l", "right", ebiten.KeyRight, ebiten.KeyL),
		Choose:        key.New("enter", "choose", ebiten.KeyEnter, ebiten.KeyNumpadEnter),
		PromptStyle:   lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		ChoiceStyle:   lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		SelectedStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#f1fa8c")),
		focused:       true,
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

// Update polls choice input.
func (m *Model) Update() {
	m.chosen = false
	if !m.focused || len(m.Choices) == 0 {
		return
	}
	switch {
	case m.Left.Repeated():
		m.Cursor = (m.Cursor - 1 + len(m.Choices)) % len(m.Choices)
	case m.Right.Repeated():
		m.Cursor = (m.Cursor + 1) % len(m.Choices)
	case m.Choose.JustPressed():
		m.chosen = true
	}
}

// Chosen reports whether the selected choice was chosen this update.
func (m Model) Chosen() bool {
	return m.chosen
}

// Selected returns the current choice.
func (m Model) Selected() (string, bool) {
	if len(m.Choices) == 0 || m.Cursor < 0 || m.Cursor >= len(m.Choices) {
		return "", false
	}
	return m.Choices[m.Cursor], true
}

// View renders the prompt.
func (m Model) View() string {
	parts := make([]string, 0, len(m.Choices))
	for i, choice := range m.Choices {
		rendered := m.ChoiceStyle.Render(" " + choice + " ")
		if i == m.Cursor {
			rendered = m.SelectedStyle.Render(" " + choice + " ")
		}
		parts = append(parts, rendered)
	}
	if m.Prompt == "" {
		return strings.Join(parts, " ")
	}
	return m.PromptStyle.Render(m.Prompt) + "\n" + strings.Join(parts, " ")
}
