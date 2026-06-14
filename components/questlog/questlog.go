// Package questlog renders quest objectives.
package questlog

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Objective is one checklist item.
type Objective struct {
	Text string
	Done bool
}

// Quest is one quest entry.
type Quest struct {
	Title      string
	Objectives []Objective
	Complete   bool
}

// Model tracks quests.
type Model struct {
	Quests []Quest
	Width  int

	TitleStyle lipgloss.Style
	DoneStyle  lipgloss.Style
	TodoStyle  lipgloss.Style
}

// New returns a quest log.
func New(width int, quests []Quest) Model {
	return Model{
		Quests:     quests,
		Width:      max(width, 1),
		TitleStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#f1fa8c")).Bold(true),
		DoneStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")).Strikethrough(true),
		TodoStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
	}
}

// View renders all quests.
func (m Model) View() string {
	lines := []string{}
	for _, quest := range m.Quests {
		title := m.TitleStyle.MaxWidth(m.Width).Render(quest.Title)
		if quest.Complete {
			title = m.DoneStyle.MaxWidth(m.Width).Render(quest.Title)
		}
		lines = append(lines, title)
		for _, objective := range quest.Objectives {
			prefix := "[ ] "
			style := m.TodoStyle
			if objective.Done {
				prefix = "[x] "
				style = m.DoneStyle
			}
			lines = append(lines, style.MaxWidth(m.Width).Render(prefix+objective.Text))
		}
	}
	return strings.Join(lines, "\n")
}
