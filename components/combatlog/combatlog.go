// Package combatlog renders color-coded combat messages.
package combatlog

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"kamefrede.xyz/shrimpgloss/components/gamelog"
)

// Kind describes the message channel.
type Kind int

// Combat message kinds.
const (
	Info Kind = iota
	Hit
	Heal
	Miss
	Critical
)

// Model wraps a game log with combat styles.
type Model struct {
	Log gamelog.Model

	InfoStyle     lipgloss.Style
	HitStyle      lipgloss.Style
	HealStyle     lipgloss.Style
	MissStyle     lipgloss.Style
	CriticalStyle lipgloss.Style
}

// New returns a combat log.
func New(width, height int) Model {
	return Model{
		Log:           gamelog.New(width, height),
		InfoStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		HitStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("#ff5555")),
		HealStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b")),
		MissStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		CriticalStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#f1fa8c")).Bold(true),
	}
}

// Add appends a typed combat message.
func (m *Model) Add(kind Kind, text string) {
	m.Log.AddStyled(text, m.style(kind))
}

// Damage appends a standard damage message.
func (m *Model) Damage(actor, target string, amount int) {
	m.Add(Hit, fmt.Sprintf("%s hits %s for %d", actor, target, amount))
}

// View renders the log.
func (m Model) View() string {
	return m.Log.View()
}

func (m Model) style(kind Kind) lipgloss.Style {
	switch kind {
	case Hit:
		return m.HitStyle
	case Heal:
		return m.HealStyle
	case Miss:
		return m.MissStyle
	case Critical:
		return m.CriticalStyle
	default:
		return m.InfoStyle
	}
}
