// Package textinput provides a single-line Ebiten text input component.
package textinput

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

// EchoMode controls how text is rendered.
type EchoMode int

// Echo modes.
const (
	EchoNormal EchoMode = iota
	EchoPassword
)

// Model tracks single-line text input state.
type Model struct {
	Width       int
	Prompt      string
	Placeholder string
	EchoMode    EchoMode
	EchoChar    string
	CharLimit   int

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
	xOffset             int
}

// New returns a text input.
func New(width int) Model {
	return Model{
		Width:            max(width, 1),
		Prompt:           "> ",
		EchoChar:         "*",
		PromptStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd")),
		TextStyle:        lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2")),
		PlaceholderStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")),
		Cursor:           cursor.New(),
	}
}

// SetFocus sets whether the input accepts text.
func (m *Model) SetFocus(focused bool) {
	m.ensureComposer()
	if m.focused && !focused {
		m.composer.Finish()
	}
	m.focused = focused
	m.Cursor.SetFocus(focused)
}

// Focused reports whether the input accepts text.
func (m Model) Focused() bool {
	return m.focused
}

// Text returns committed text.
func (m Model) Text() string {
	return m.text
}

// SetText replaces committed text and moves the cursor to the end.
func (m *Model) SetText(text string) {
	if m.CharLimit > 0 {
		text = string([]rune(text)[:min(len([]rune(text)), m.CharLimit)])
	}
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
	m.cleanSingleLine()
	m.enforceLimit()
	m.updateOffset()
	return nil
}

// View renders the input.
func (m Model) View() string {
	prompt := m.PromptStyle.Render(m.Prompt)
	rendered := m.renderText()
	if rendered == "" && !m.Focused() && m.Placeholder != "" {
		return prompt + m.PlaceholderStyle.Render(ansi.GraphemeWidth.Cut(m.Placeholder, 0, m.Width))
	}

	cursorIndex := m.cursorDisplayIndex(rendered)
	left := ansi.GraphemeWidth.Cut(rendered, m.xOffset, cursorIndex)
	right := ansi.GraphemeWidth.Cut(rendered, cursorIndex, m.xOffset+m.Width)
	if right == "" {
		right = " "
	}

	first, rest := splitFirstGrapheme(right)
	return prompt + m.TextStyle.Render(left) + m.Cursor.View(m.TextStyle.Render(first)) + m.TextStyle.Render(rest)
}

func (m *Model) handleKeys() {
	text := m.text
	start, end := m.selectionStart, m.selectionEnd

	switch {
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
		start = 0
		end = 0
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		start = len(text)
		end = len(text)
	}

	m.text = text
	m.selectionStart = start
	m.selectionEnd = end
}

func (m *Model) cleanSingleLine() {
	clean := strings.ReplaceAll(m.text, "\n", "")
	if clean == m.text {
		return
	}
	start, end := m.selectionStart, m.selectionEnd
	text := m.text
	start -= strings.Count(text[:start], "\n")
	end -= strings.Count(text[:end], "\n")
	m.text = clean
	m.selectionStart = start
	m.selectionEnd = end
}

func (m *Model) enforceLimit() {
	if m.CharLimit <= 0 {
		return
	}
	runes := []rune(m.text)
	if len(runes) <= m.CharLimit {
		return
	}
	limited := string(runes[:m.CharLimit])
	m.selectionStart = min(m.selectionStart, len(limited))
	m.selectionEnd = min(m.selectionEnd, len(limited))
	m.text = limited
}

func (m *Model) updateOffset() {
	cursorIndex := m.cursorDisplayIndex(m.renderText())
	if cursorIndex < m.xOffset {
		m.xOffset = cursorIndex
	}
	if cursorIndex >= m.xOffset+m.Width {
		m.xOffset = cursorIndex - m.Width + 1
	}
	m.xOffset = max(m.xOffset, 0)
}

func (m Model) renderText() string {
	text := m.textForRendering()
	if m.EchoMode == EchoPassword {
		return strings.Repeat(m.EchoChar, len([]rune(text)))
	}
	return text
}

func (m Model) cursorDisplayIndex(rendered string) int {
	source := m.textForRendering()
	start := min(m.renderCursorByteIndex(), len(source))
	if m.EchoMode == EchoPassword {
		return min(utf8.RuneCountInString(source[:start]), len([]rune(rendered)))
	}
	return ansi.GraphemeWidth.StringWidth(source[:start])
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
	cellHeight := max(m.bounds.Dy(), 1)
	cursorIndex := m.cursorDisplayIndex(m.renderText())
	visibleIndex := min(max(cursorIndex-m.xOffset, 0), m.Width)
	x := m.bounds.Min.X + (promptWidth+visibleIndex)*cellWidth
	return image.Rect(x, m.bounds.Min.Y, x+1, m.bounds.Min.Y+cellHeight)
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

func splitFirstGrapheme(text string) (string, string) {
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
