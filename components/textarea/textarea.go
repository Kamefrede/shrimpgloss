// Package textarea provides a multiline Ebiten text input component.
package textarea

import (
	"image"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hajimehoshi/ebiten/v2"
	etextinput "github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"kamefrede.xyz/shrimpgloss/components/cursor"
)

// Model tracks multiline text input state.
type Model struct {
	Width       int
	Height      int
	Prompt      string
	Placeholder string

	PromptStyle      lipgloss.Style
	TextStyle        lipgloss.Style
	PlaceholderStyle lipgloss.Style

	Cursor cursor.Model

	focused             bool
	text                string
	selectionStart      int
	selectionEnd        int
	composer            etextinput.Composer
	composition         string
	compositionSelStart int
	imeTextStart        int
	imeTextEnd          int
	bounds              image.Rectangle
	yOffset             int
}

// New returns a textarea.
func New(width, height int) Model {
	return Model{
		Width:            max(width, 1),
		Height:           max(height, 1),
		Prompt:           "│ ",
		PromptStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		TextStyle:        lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		PlaceholderStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		Cursor:           cursor.New(),
	}
}

// SetFocus sets whether the textarea accepts text.
func (m *Model) SetFocus(focused bool) {
	m.ensureComposer()
	if m.focused && !focused {
		m.composer.Finish()
	}
	m.focused = focused
	m.Cursor.SetFocus(focused)
}

// Focused reports whether the textarea accepts text.
func (m Model) Focused() bool {
	return m.focused
}

// Text returns committed text.
func (m Model) Text() string {
	return m.text
}

// SetText replaces committed text and moves the cursor to the end.
func (m *Model) SetText(text string) {
	m.text = text
	m.selectionStart = len(text)
	m.selectionEnd = len(text)
	m.composition = ""
	m.compositionSelStart = 0
	m.updateOffset()
}

// Update handles text input. Bounds should describe the current cursor area in screen pixels.
func (m *Model) Update(bounds image.Rectangle) error {
	m.ensureComposer()
	m.bounds = bounds
	if !m.Focused() {
		m.composer.Finish()
		return nil
	}

	handled, err := m.composer.Update()
	if err != nil {
		return err
	}
	m.Cursor.Update()
	if !handled {
		m.handleKeys()
	}
	m.updateOffset()
	return nil
}

// View renders the visible textarea content.
func (m Model) View() string {
	text := m.textForRendering()
	if text == "" && !m.Focused() && m.Placeholder != "" {
		return m.placeholderView()
	}

	cursorLine, cursorCol := m.cursorPosition(text)
	lines := strings.Split(text, "\n")
	out := make([]string, 0, m.Height)
	for y := range m.Height {
		lineIndex := m.yOffset + y
		prompt := m.PromptStyle.Render(m.Prompt)
		if lineIndex >= len(lines) {
			out = append(out, prompt)
			continue
		}

		line := lines[lineIndex]
		if lineIndex == cursorLine {
			left := ansi.GraphemeWidth.Cut(line, 0, cursorCol)
			right := ansi.GraphemeWidth.Cut(line, cursorCol, m.Width)
			if right == "" {
				right = " "
			}
			first, rest := splitFirstRune(right)
			out = append(out, prompt+m.TextStyle.Render(left)+m.Cursor.View(m.TextStyle.Render(first))+m.TextStyle.Render(rest))
			continue
		}
		out = append(out, prompt+m.TextStyle.Render(ansi.GraphemeWidth.Cut(line, 0, m.Width)))
	}
	return strings.Join(out, "\n")
}

func (m Model) placeholderView() string {
	lines := make([]string, m.Height)
	for i := range lines {
		prompt := m.PromptStyle.Render(m.Prompt)
		if i == 0 {
			lines[i] = prompt + m.PlaceholderStyle.Render(ansi.GraphemeWidth.Cut(m.Placeholder, 0, m.Width))
		} else {
			lines[i] = prompt
		}
	}
	return strings.Join(lines, "\n")
}

func (m *Model) handleKeys() {
	text := m.text
	start, end := m.selectionStart, m.selectionEnd

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
		text = text[:start] + "\n" + text[end:]
		start += len("\n")
		end = start
	case keyRepeated(ebiten.KeyBackspace):
		text, start, end = deleteBeforeSelection(text, start, end)
	case keyRepeated(ebiten.KeyDelete):
		text, start, end = deleteAfterSelection(text, start, end)
	case keyRepeated(ebiten.KeyLeft):
		start = previousRuneIndex(text, start)
		end = start
	case keyRepeated(ebiten.KeyRight):
		end = nextRuneIndex(text, end)
		start = end
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		start = lineStart(text, start)
		end = start
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		start = lineEnd(text, start)
		end = start
	}

	m.text = text
	m.selectionStart = start
	m.selectionEnd = end
}

func (m *Model) updateOffset() {
	line, _ := m.cursorPosition(m.textForRendering())
	if line < m.yOffset {
		m.yOffset = line
	}
	if line >= m.yOffset+m.Height {
		m.yOffset = line - m.Height + 1
	}
	m.yOffset = max(m.yOffset, 0)
}

func (m Model) cursorPosition(text string) (line int, col int) {
	start := m.renderCursorByteIndex()
	start = min(start, len(text))
	lineStart := 0
	for i, r := range text[:start] {
		if r == '\n' {
			line++
			lineStart = i + 1
		}
	}
	return line, ansi.GraphemeWidth.StringWidth(text[lineStart:start])
}

func (m *Model) ensureComposer() {
	m.composer.OnNewSession = m.onNewIMESession
	m.composer.OnComposition = m.onIMEComposition
	m.composer.OnCommit = m.onIMECommit
}

func (m *Model) onNewIMESession() *etextinput.SessionOptions {
	before, after := m.lineAroundSelection()
	m.imeTextStart = m.selectionStart - len(before)
	m.imeTextEnd = m.selectionStart + len(after)
	return &etextinput.SessionOptions{
		CaretBounds:     m.caretBounds(),
		TextBeforeCaret: before,
		TextAfterCaret:  after,
	}
}

func (m *Model) onIMEComposition(c *etextinput.Composition) {
	m.composition = c.Text()
	m.compositionSelStart, _ = c.SelectionRangeInBytes()
}

func (m *Model) onIMECommit(c *etextinput.Commit) {
	if before, after := c.IsSurroundingTextReplaced(); before || after {
		newBefore, newAfter := c.SurroundingText()
		m.text = m.text[:m.imeTextStart] + newBefore + c.Text() + newAfter + m.text[m.imeTextEnd:]
		m.selectionStart = m.imeTextStart + len(newBefore) + len(c.Text())
		m.selectionEnd = m.selectionStart
		return
	}
	m.replaceSelection(c.Text())
}

func (m Model) lineAroundSelection() (before, after string) {
	lineStart := strings.LastIndexByte(m.text[:m.selectionStart], '\n') + 1
	rel := strings.IndexByte(m.text[m.selectionStart:], '\n')
	lineEnd := len(m.text)
	if rel >= 0 {
		lineEnd = m.selectionStart + rel
	}
	return m.text[lineStart:m.selectionStart], m.text[m.selectionStart:lineEnd]
}

func (m *Model) replaceSelection(text string) {
	m.text = m.text[:m.selectionStart] + text + m.text[m.selectionEnd:]
	m.selectionStart += len(text)
	m.selectionEnd = m.selectionStart
	m.composition = ""
	m.compositionSelStart = 0
}

func (m Model) textForRendering() string {
	if m.composition == "" {
		return m.text
	}
	return m.text[:m.selectionStart] + m.composition + m.text[m.selectionStart:]
}

func (m Model) renderCursorByteIndex() int {
	if m.composition == "" {
		return m.selectionStart
	}
	return m.selectionStart + m.compositionSelStart
}

func (m Model) caretBounds() image.Rectangle {
	promptWidth := ansi.GraphemeWidth.StringWidth(m.Prompt)
	totalWidth := max(promptWidth+m.Width, 1)
	cellWidth := max(m.bounds.Dx()/totalWidth, 1)
	cellHeight := max(m.bounds.Dy()/m.Height, 1)
	line, col := m.cursorPosition(m.textForRendering())
	visibleLine := min(max(line-m.yOffset, 0), m.Height-1)
	x := m.bounds.Min.X + (promptWidth+col)*cellWidth
	y := m.bounds.Min.Y + visibleLine*cellHeight
	return image.Rect(x, y, x+1, y+cellHeight)
}

func deleteBeforeSelection(text string, start, end int) (string, int, int) {
	if start != end {
		return text[:start] + text[end:], start, start
	}
	if start == 0 {
		return text, start, end
	}
	prev := previousRuneIndex(text, start)
	return text[:prev] + text[end:], prev, prev
}

func deleteAfterSelection(text string, start, end int) (string, int, int) {
	if start != end {
		return text[:start] + text[end:], start, start
	}
	if end >= len(text) {
		return text, start, end
	}
	next := nextRuneIndex(text, end)
	return text[:start] + text[next:], start, start
}

func previousRuneIndex(text string, index int) int {
	if index <= 0 {
		return 0
	}
	_, size := utf8.DecodeLastRuneInString(text[:index])
	return index - size
}

func nextRuneIndex(text string, index int) int {
	if index >= len(text) {
		return len(text)
	}
	_, size := utf8.DecodeRuneInString(text[index:])
	return index + size
}

func lineStart(text string, index int) int {
	return strings.LastIndex(text[:index], "\n") + 1
}

func lineEnd(text string, index int) int {
	next := strings.Index(text[index:], "\n")
	if next == -1 {
		return len(text)
	}
	return index + next
}

func splitFirstRune(text string) (string, string) {
	if text == "" {
		return " ", ""
	}
	_, size := utf8.DecodeRuneInString(text)
	return text[:size], text[size:]
}

func keyRepeated(k ebiten.Key) bool {
	duration := inpututil.KeyPressDuration(k)
	return duration == 1 || duration > 20 && (duration-20)%4 == 0
}
