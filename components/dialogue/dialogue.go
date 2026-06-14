// Package dialogue renders game dialogue boxes.
package dialogue

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Model tracks a dialogue box with optional choices.
type Model struct {
	Speaker string
	Text    string
	Choices []string

	Width  int
	Reveal int
	Cursor int

	Advance key.Binding
	Up      key.Binding
	Down    key.Binding

	BoxStyle      lipgloss.Style
	SpeakerStyle  lipgloss.Style
	TextStyle     lipgloss.Style
	ChoiceStyle   lipgloss.Style
	SelectedStyle lipgloss.Style

	focused bool
	chosen  bool
}

// New returns a dialogue model.
func New(width int) Model {
	return Model{
		Width:         max(width, 1),
		Advance:       key.New("space/enter", "advance", ebiten.KeySpace, ebiten.KeyEnter, ebiten.KeyNumpadEnter),
		Up:            key.New("↑/k", "choice up", ebiten.KeyUp, ebiten.KeyK),
		Down:          key.New("↓/j", "choice down", ebiten.KeyDown, ebiten.KeyJ),
		BoxStyle:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#6272a4")).Padding(0, 1),
		SpeakerStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#f1fa8c")).Bold(true),
		TextStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		ChoiceStyle:   lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		SelectedStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")),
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

// Done reports whether all text has been revealed.
func (m Model) Done() bool {
	return m.Reveal >= len([]rune(m.Text))
}

// Update advances reveal and choice input.
func (m *Model) Update() {
	m.chosen = false
	if !m.focused {
		return
	}
	if !m.Done() {
		if m.Advance.JustPressed() {
			m.Reveal = len([]rune(m.Text))
			return
		}
		m.Reveal = min(m.Reveal+1, len([]rune(m.Text)))
		return
	}
	if len(m.Choices) == 0 {
		m.chosen = m.Advance.JustPressed()
		return
	}
	switch {
	case m.Up.Repeated():
		m.Cursor = (m.Cursor - 1 + len(m.Choices)) % len(m.Choices)
	case m.Down.Repeated():
		m.Cursor = (m.Cursor + 1) % len(m.Choices)
	case m.Advance.JustPressed():
		m.chosen = true
	}
}

// Chosen reports whether the dialogue was advanced or a choice was selected.
func (m Model) Chosen() bool {
	return m.chosen
}

// Selected returns the selected choice.
func (m Model) Selected() (string, bool) {
	if len(m.Choices) == 0 || m.Cursor < 0 || m.Cursor >= len(m.Choices) {
		return "", false
	}
	return m.Choices[m.Cursor], true
}

// View renders the dialogue.
func (m Model) View() string {
	lines := []string{}
	if m.Speaker != "" {
		lines = append(lines, m.SpeakerStyle.Render(m.Speaker))
	}
	runes := []rune(m.Text)
	visible := string(runes[:min(max(m.Reveal, 0), len(runes))])
	lines = append(lines, m.TextStyle.Width(m.Width).Render(ansi.Wordwrap(visible, m.Width, "")))
	if m.Done() {
		for i, choice := range m.Choices {
			line := m.ChoiceStyle.Render("  " + choice)
			if i == m.Cursor {
				line = m.SelectedStyle.Width(m.Width).Render("> " + choice)
			}
			lines = append(lines, line)
		}
	}
	return m.BoxStyle.Width(max(m.Width+4, 1)).Render(strings.Join(lines, "\n"))
}
