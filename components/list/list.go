// Package list renders a filterable list component.
package list

import (
	"fmt"
	"image"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"

	"kamefrede.xyz/shrimpgloss/components/key"
	"kamefrede.xyz/shrimpgloss/components/paginator"
	"kamefrede.xyz/shrimpgloss/components/textinput"
)

// Item is one rendered list item.
type Item struct {
	Title       string
	Description string
}

// Model tracks list selection, pagination, and filtering.
type Model struct {
	Items  []Item
	Width  int
	Height int
	Cursor int

	Filtering bool
	Filter    textinput.Model
	Paginator paginator.Model

	Up        key.Binding
	Down      key.Binding
	FilterKey key.Binding
	CloseKey  key.Binding

	TitleStyle       lipgloss.Style
	DescriptionStyle lipgloss.Style
	SelectedStyle    lipgloss.Style
	StatusStyle      lipgloss.Style

	focused bool
}

// New returns a focused list.
func New(width, height int, items []Item) Model {
	filter := textinput.New(max(width-10, 1))
	filter.Prompt = "filter "
	filter.SetFocus(false)

	m := Model{
		Items:            items,
		Width:            max(width, 1),
		Height:           max(height, 1),
		Filter:           filter,
		Paginator:        paginator.New(1),
		Up:               key.New("↑/k", "up", ebiten.KeyUp, ebiten.KeyK),
		Down:             key.New("↓/j", "down", ebiten.KeyDown, ebiten.KeyJ),
		FilterKey:        key.New("/", "filter", ebiten.KeySlash),
		CloseKey:         key.New("esc", "close filter", ebiten.KeyEscape),
		TitleStyle:       lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		DescriptionStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#9aa3b2")),
		SelectedStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("#10131a")).Background(lipgloss.Color("#8be9fd")),
		StatusStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		focused:          true,
	}
	m.syncPaginator()
	return m
}

// SetFocus sets whether Update polls input.
func (m *Model) SetFocus(focused bool) {
	m.focused = focused
	if !focused {
		m.Filter.SetFocus(false)
	}
}

// Focused reports whether Update polls input.
func (m Model) Focused() bool {
	return m.focused
}

// Update polls list and filter input. Bounds is passed to the filter input when filtering.
func (m *Model) Update(bounds image.Rectangle) error {
	if !m.focused {
		return nil
	}

	if m.Filtering {
		if err := m.Filter.Update(bounds); err != nil {
			return err
		}
		if m.CloseKey.JustPressed() {
			m.Filtering = false
			m.Filter.SetFocus(false)
		}
		m.clampCursor()
		m.syncPaginator()
		return nil
	}

	switch {
	case m.FilterKey.JustPressed():
		m.Filtering = true
		m.Filter.SetFocus(true)
	case m.Up.Repeated():
		m.Cursor = max(m.Cursor-1, 0)
	case m.Down.Repeated():
		m.Cursor = min(m.Cursor+1, max(len(m.filteredItems())-1, 0))
	}
	m.syncPaginator()
	return nil
}

// View renders the visible list.
func (m Model) View() string {
	items := m.filteredItems()
	lines := make([]string, 0, m.Height+2)
	start := m.Paginator.Page * m.Height
	end := min(start+m.Height, len(items))
	for i := start; i < end; i++ {
		item := items[i]
		line := m.renderItem(item)
		if i == m.Cursor {
			line = m.SelectedStyle.Width(m.Width).Render(line)
		}
		lines = append(lines, line)
	}
	for len(lines) < m.Height {
		lines = append(lines, "")
	}

	status := fmt.Sprintf("%d/%d", min(m.Cursor+1, len(items)), len(items))
	if len(items) == 0 {
		status = "0/0"
	}
	lines = append(lines, m.StatusStyle.Render(status+"  "+m.Paginator.View()))
	if m.Filtering || m.Filter.Text() != "" {
		lines = append(lines, m.Filter.View())
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderItem(item Item) string {
	titleWidth := max(m.Width/3, 1)
	descWidth := max(m.Width-titleWidth-1, 1)
	title := m.TitleStyle.Width(titleWidth).MaxWidth(titleWidth).Render(item.Title)
	desc := m.DescriptionStyle.Width(descWidth).MaxWidth(descWidth).Render(item.Description)
	return title + " " + desc
}

func (m *Model) syncPaginator() {
	m.clampCursor()
	pages := max((len(m.filteredItems())+m.Height-1)/m.Height, 1)
	m.Paginator.SetPages(pages)
	m.Paginator.SetPage(m.Cursor / max(m.Height, 1))
}

func (m *Model) clampCursor() {
	m.Cursor = min(max(m.Cursor, 0), max(len(m.filteredItems())-1, 0))
}

func (m Model) filteredItems() []Item {
	query := strings.ToLower(strings.TrimSpace(m.Filter.Text()))
	if query == "" {
		return m.Items
	}
	items := make([]Item, 0, len(m.Items))
	for _, item := range m.Items {
		title := strings.ToLower(item.Title)
		desc := strings.ToLower(item.Description)
		if strings.Contains(title, query) || strings.Contains(desc, query) {
			items = append(items, item)
		}
	}
	return items
}
