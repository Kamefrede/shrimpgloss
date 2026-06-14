// Package table renders selectable tabular data.
package table

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
	"kamefrede.xyz/shrimpgloss/components/viewport"
)

// Column describes a table column.
type Column struct {
	Title string
	Width int
}

// Model tracks table rows and selection.
type Model struct {
	Columns []Column
	Rows    [][]string
	Cursor  int
	Height  int

	Up   key.Binding
	Down key.Binding

	HeaderStyle   lipgloss.Style
	CellStyle     lipgloss.Style
	SelectedStyle lipgloss.Style

	viewport viewport.Model
	focused  bool
}

// New returns a focused table.
func New(columns []Column, rows [][]string, height int) Model {
	m := Model{
		Columns:       columns,
		Rows:          rows,
		Height:        max(height, 1),
		Up:            key.New("↑/k", "up", ebiten.KeyUp, ebiten.KeyK),
		Down:          key.New("↓/j", "down", ebiten.KeyDown, ebiten.KeyJ),
		HeaderStyle:   lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#8be9fd")),
		CellStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		SelectedStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")),
		focused:       true,
	}
	m.viewport = viewport.New(m.width(), m.Height)
	m.SetRows(rows)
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

// SetRows replaces the table rows.
func (m *Model) SetRows(rows [][]string) {
	m.Rows = rows
	m.Cursor = min(max(m.Cursor, 0), max(len(m.Rows)-1, 0))
	m.syncViewport()
}

// SetHeight updates the visible body height.
func (m *Model) SetHeight(height int) {
	m.Height = max(height, 1)
	m.viewport.SetSize(m.width(), m.Height)
	m.syncViewport()
}

// Update polls row navigation when focused.
func (m *Model) Update() {
	if !m.focused {
		return
	}
	switch {
	case m.Up.Repeated():
		m.MoveUp(1)
	case m.Down.Repeated():
		m.MoveDown(1)
	}
}

// MoveUp moves selection up n rows.
func (m *Model) MoveUp(n int) {
	m.Cursor = max(m.Cursor-n, 0)
	m.syncViewport()
}

// MoveDown moves selection down n rows.
func (m *Model) MoveDown(n int) {
	m.Cursor = min(m.Cursor+n, max(len(m.Rows)-1, 0))
	m.syncViewport()
}

// View renders the table.
func (m Model) View() string {
	if len(m.Columns) == 0 {
		return ""
	}
	header := m.renderRow(m.headerCells(), m.HeaderStyle)
	body := m.viewport.View()
	if body == "" {
		return header
	}
	return header + "\n" + body
}

func (m *Model) syncViewport() {
	m.viewport.SetSize(m.width(), m.Height)
	if m.Cursor < m.viewport.YOffset {
		m.viewport.YOffset = m.Cursor
	}
	if m.Cursor >= m.viewport.YOffset+m.Height {
		m.viewport.YOffset = m.Cursor - m.Height + 1
	}
	m.viewport.SetContent(m.renderBody())
}

func (m Model) renderBody() string {
	lines := make([]string, len(m.Rows))
	for i, row := range m.Rows {
		style := m.CellStyle
		if i == m.Cursor {
			style = m.SelectedStyle
		}
		lines[i] = m.renderRow(row, style)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderRow(cells []string, style lipgloss.Style) string {
	parts := make([]string, len(m.Columns))
	for i, column := range m.Columns {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}
		width := max(column.Width, 1)
		parts[i] = style.Width(width).MaxWidth(width).Render(cell)
	}
	return strings.Join(parts, " ")
}

func (m Model) headerCells() []string {
	cells := make([]string, len(m.Columns))
	for i, column := range m.Columns {
		cells[i] = column.Title
	}
	return cells
}

func (m Model) width() int {
	width := max(len(m.Columns)-1, 0)
	for _, column := range m.Columns {
		width += max(column.Width, 1)
	}
	return width
}
