// Package help renders compact key binding help.
package help

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"kamefrede.xyz/shrimpgloss/components/key"
)

// Model renders short and expanded help rows.
type Model struct {
	ShowAll bool

	Short []key.Binding
	Full  [][]key.Binding

	KeyStyle  lipgloss.Style
	DescStyle lipgloss.Style

	Separator string
}

// New returns a help model with restrained default styling.
func New(short []key.Binding, full [][]key.Binding) Model {
	return Model{
		Short:     short,
		Full:      full,
		KeyStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd")),
		DescStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		Separator: "  ",
	}
}

// View renders the help text.
func (m Model) View() string {
	if m.ShowAll {
		return m.fullView()
	}
	return m.row(m.Short)
}

func (m Model) fullView() string {
	groups := m.Full
	if len(groups) == 0 && len(m.Short) > 0 {
		groups = [][]key.Binding{m.Short}
	}

	lines := make([]string, 0, len(groups))
	for _, group := range groups {
		row := m.row(group)
		if row != "" {
			lines = append(lines, row)
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) row(bindings []key.Binding) string {
	parts := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		if !binding.Enabled() {
			continue
		}
		keyText, desc := binding.Help()
		if keyText == "" || desc == "" {
			continue
		}
		parts = append(parts, m.KeyStyle.Render(keyText)+" "+m.DescStyle.Render(desc))
	}
	return strings.Join(parts, m.Separator)
}
