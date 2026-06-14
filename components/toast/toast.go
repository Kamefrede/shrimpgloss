// Package toast renders temporary notices.
package toast

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Message is one toast entry.
type Message struct {
	Text      string
	TTL       time.Duration
	CreatedAt time.Time
	Style     lipgloss.Style
}

// Model tracks active toasts.
type Model struct {
	Messages []Message
	Width    int
	Limit    int

	Style lipgloss.Style
}

// New returns a toast stack.
func New(width int) Model {
	return Model{
		Width: max(width, 1),
		Limit: 3,
		Style: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#f1fa8c")),
	}
}

// Push adds a toast with a time-to-live.
func (m *Model) Push(text string, ttl time.Duration) {
	m.Messages = append(m.Messages, Message{Text: text, TTL: ttl, CreatedAt: time.Now()})
	if len(m.Messages) > max(m.Limit, 1) {
		m.Messages = m.Messages[len(m.Messages)-max(m.Limit, 1):]
	}
}

// Update removes expired toasts.
func (m *Model) Update(now time.Time) {
	active := m.Messages[:0]
	for _, msg := range m.Messages {
		if msg.TTL <= 0 || now.Sub(msg.CreatedAt) < msg.TTL {
			active = append(active, msg)
		}
	}
	m.Messages = active
}

// View renders active toasts.
func (m Model) View() string {
	lines := make([]string, 0, len(m.Messages))
	for _, msg := range m.Messages {
		style := msg.Style
		if style.GetForeground() == nil && style.GetBackground() == nil {
			style = m.Style
		}
		lines = append(lines, style.Width(max(m.Width, 1)).MaxWidth(max(m.Width, 1)).Render(msg.Text))
	}
	return strings.Join(lines, "\n")
}
