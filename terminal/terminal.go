// Package terminal adapts Lip Gloss-style ANSI strings to Ebitengine images.
package terminal

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const defaultFontSize = 16

var (
	defaultForeground = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	black             = color.RGBA{A: 0xff}
)

// Options configures a Terminal.
type Options struct {
	Columns int
	Rows    int

	FontSize       float64
	RegularFace    text.Face
	BoldFace       text.Face
	ItalicFace     text.Face
	BoldItalicFace text.Face

	DefaultForeground color.Color
	DefaultBackground color.Color
}

type faces struct {
	regular    text.Face
	bold       text.Face
	italic     text.Face
	boldItalic text.Face
}

// Terminal renders an ANSI-styled terminal grid at the origin of a destination image.
type Terminal struct {
	screen *uv.Window
	view   string

	faces faces

	defaultForeground color.Color
	defaultBackground color.Color

	cellWidth  int
	cellHeight int
}

// New creates a terminal with its own logical cell buffer.
func New(opts Options) (*Terminal, error) {
	if opts.Columns <= 0 {
		return nil, fmt.Errorf("terminal columns must be positive: %d", opts.Columns)
	}
	if opts.Rows <= 0 {
		return nil, fmt.Errorf("terminal rows must be positive: %d", opts.Rows)
	}

	size := opts.FontSize
	if size <= 0 {
		size = defaultFontSize
	}

	faces, err := resolveFaces(opts, size)
	if err != nil {
		return nil, err
	}
	cellWidth, cellHeight := measureCell(faces.regular)

	fg := opts.DefaultForeground
	if fg == nil {
		fg = defaultForeground
	}

	return &Terminal{
		screen:            uv.NewWindow(opts.Columns, opts.Rows, ansi.GraphemeWidth),
		faces:             faces,
		defaultForeground: fg,
		defaultBackground: opts.DefaultBackground,
		cellWidth:         cellWidth,
		cellHeight:        cellHeight,
	}, nil
}

func resolveFaces(opts Options, size float64) (faces, error) {
	if opts.RegularFace == nil {
		faces, err := defaultFaces(size)
		if err != nil {
			return faces, err
		}
		if opts.BoldFace != nil {
			faces.bold = opts.BoldFace
		}
		if opts.ItalicFace != nil {
			faces.italic = opts.ItalicFace
		}
		if opts.BoldItalicFace != nil {
			faces.boldItalic = opts.BoldItalicFace
		}
		return faces, nil
	}

	faces := faces{
		regular:    opts.RegularFace,
		bold:       opts.BoldFace,
		italic:     opts.ItalicFace,
		boldItalic: opts.BoldItalicFace,
	}
	if faces.bold == nil {
		faces.bold = faces.regular
	}
	if faces.italic == nil {
		faces.italic = faces.regular
	}
	if faces.boldItalic == nil {
		faces.boldItalic = faces.regular
	}
	return faces, nil
}

func measureCell(face text.Face) (int, int) {
	metrics := face.Metrics()
	maxAdvance := 0.0
	for r := ' '; r <= '~'; r++ {
		s := string(r)
		maxAdvance = max(maxAdvance, text.AdvanceAt(s, len(s), face))
	}

	// WezTerm derives terminal cell width from font metrics by taking the
	// widest printable ASCII advance, which avoids clipping non-square mono fonts.
	cellWidth := int(math.Ceil(maxAdvance))
	cellHeight := int(math.Ceil(metrics.HAscent + metrics.HDescent + metrics.HLineGap))
	return max(cellWidth, 1), max(cellHeight, 1)
}

// Resize changes the logical terminal grid and re-renders the latest view.
func (t *Terminal) Resize(cols, rows int) error {
	if cols <= 0 {
		return fmt.Errorf("terminal columns must be positive: %d", cols)
	}
	if rows <= 0 {
		return fmt.Errorf("terminal rows must be positive: %d", rows)
	}
	t.screen.Resize(cols, rows)
	t.SetView(t.view)
	return nil
}

// SetView parses an ANSI-styled string into the terminal cell buffer.
func (t *Terminal) SetView(view string) {
	t.view = view
	reportMalformedANSI(view)

	styled := uv.NewStyledString(view)
	styled.Draw(t.screen, t.screen.Bounds())
}

// Draw renders the terminal at the destination origin without clearing dst.
func (t *Terminal) Draw(dst *ebiten.Image) {
	if dst == nil {
		return
	}
	t.drawBackgrounds(dst)
	t.drawText(dst)
	t.drawDecorations(dst)
}

// CellWidth returns the terminal cell width in pixels.
func (t *Terminal) CellWidth() int {
	return t.cellWidth
}

// CellHeight returns the terminal cell height in pixels.
func (t *Terminal) CellHeight() int {
	return t.cellHeight
}

// Columns returns the logical terminal width in cells.
func (t *Terminal) Columns() int {
	return t.screen.Bounds().Dx()
}

// Rows returns the logical terminal height in cells.
func (t *Terminal) Rows() int {
	return t.screen.Bounds().Dy()
}

// PixelWidth returns the terminal width in pixels.
func (t *Terminal) PixelWidth() int {
	return t.Columns() * t.cellWidth
}

// PixelHeight returns the terminal height in pixels.
func (t *Terminal) PixelHeight() int {
	return t.Rows() * t.cellHeight
}

// Bounds returns the terminal pixel bounds at origin.
func (t *Terminal) Bounds() image.Rectangle {
	return image.Rect(0, 0, t.PixelWidth(), t.PixelHeight())
}

// CellAtPixel maps a terminal-local pixel to a cell.
func (t *Terminal) CellAtPixel(x, y int) (col, row int, ok bool) {
	if x < 0 || y < 0 || x >= t.PixelWidth() || y >= t.PixelHeight() {
		return 0, 0, false
	}
	return x / t.cellWidth, y / t.cellHeight, true
}

// PixelRectForCell returns the terminal-local pixel rectangle for a cell.
func (t *Terminal) PixelRectForCell(col, row int) image.Rectangle {
	x := col * t.cellWidth
	y := row * t.cellHeight
	return image.Rect(x, y, x+t.cellWidth, y+t.cellHeight)
}

func (t *Terminal) drawBackgrounds(dst *ebiten.Image) {
	for row := range t.Rows() {
		for col := 0; col < t.Columns(); {
			cell := t.screen.CellAt(col, row)
			if cell == nil || cell.IsZero() || cell.Width <= 0 {
				col++
				continue
			}

			_, bg := t.colors(cell.Style)
			if bg == nil {
				col += max(cell.Width, 1)
				continue
			}

			start := col
			col += max(cell.Width, 1)
			for col < t.Columns() {
				next := t.screen.CellAt(col, row)
				if next == nil || next.IsZero() || next.Width <= 0 {
					break
				}
				_, nextBG := t.colors(next.Style)
				if !sameColor(bg, nextBG) {
					break
				}
				col += max(next.Width, 1)
			}

			vector.FillRect(
				dst,
				float32(start*t.cellWidth),
				float32(row*t.cellHeight),
				float32((col-start)*t.cellWidth),
				float32(t.cellHeight),
				bg,
				false,
			)
		}
	}
}

func (t *Terminal) drawText(dst *ebiten.Image) {
	visible := blinkVisible()
	for row := range t.Rows() {
		for col := 0; col < t.Columns(); {
			cell := t.screen.CellAt(col, row)
			if !t.drawableText(cell, visible) {
				col++
				continue
			}

			style := textRunStyle{
				face: t.face(cell.Style),
				fg:   t.foreground(cell.Style),
			}
			start := col
			var builder strings.Builder
			for col < t.Columns() {
				next := t.screen.CellAt(col, row)
				if !t.drawableText(next, visible) {
					break
				}
				nextStyle := textRunStyle{
					face: t.face(next.Style),
					fg:   t.foreground(next.Style),
				}
				if !style.equal(nextStyle) {
					break
				}
				builder.WriteString(next.Content)
				col += max(next.Width, 1)
			}

			var opts text.DrawOptions
			opts.GeoM.Translate(float64(start*t.cellWidth), float64(row*t.cellHeight))
			opts.ColorScale.ScaleWithColor(style.fg)
			text.Draw(dst, builder.String(), style.face, &opts)
		}
	}
}

func (t *Terminal) drawDecorations(dst *ebiten.Image) {
	visible := blinkVisible()
	for row := range t.Rows() {
		for col := 0; col < t.Columns(); {
			cell := t.screen.CellAt(col, row)
			if cell == nil || cell.IsZero() || cell.Width <= 0 {
				col++
				continue
			}
			width := max(cell.Width, 1)
			if cell.Style.Attrs&uv.AttrConceal != 0 || !t.blinkAllows(cell.Style, visible) {
				col += width
				continue
			}
			x0 := float32(col * t.cellWidth)
			x1 := float32((col + width) * t.cellWidth)
			y := float32(row * t.cellHeight)
			fg := t.foreground(cell.Style)
			underline := cell.Style.Underline
			underlineColor := fg
			if cell.Style.UnderlineColor != nil {
				underlineColor = cell.Style.UnderlineColor
			}
			switch underline {
			case uv.UnderlineSingle:
				drawLine(dst, x0, x1, y+float32(t.cellHeight)-2, underlineColor)
			case uv.UnderlineDouble:
				drawLine(dst, x0, x1, y+float32(t.cellHeight)-4, underlineColor)
				drawLine(dst, x0, x1, y+float32(t.cellHeight)-1, underlineColor)
			case uv.UnderlineCurly:
				drawWavyUnderline(dst, x0, x1, y+float32(t.cellHeight)-3, underlineColor)
			case uv.UnderlineDotted:
				drawDottedUnderline(dst, x0, x1, y+float32(t.cellHeight)-2, underlineColor)
			case uv.UnderlineDashed:
				drawDashedUnderline(dst, x0, x1, y+float32(t.cellHeight)-2, underlineColor)
			}
			if cell.Style.Attrs&uv.AttrStrikethrough != 0 {
				drawLine(dst, x0, x1, y+float32(t.cellHeight)/2, fg)
			}
			col += width
		}
	}
}

func drawLine(dst *ebiten.Image, x0, x1, y float32, clr color.Color) {
	vector.StrokeLine(dst, x0, y, x1, y, 1, clr, false)
}

func drawDottedUnderline(dst *ebiten.Image, x0, x1, y float32, clr color.Color) {
	for x := x0; x < x1; x += 4 {
		vector.FillRect(dst, x, y, 1, 1, clr, false)
	}
}

func drawDashedUnderline(dst *ebiten.Image, x0, x1, y float32, clr color.Color) {
	for x := x0; x < x1; x += 6 {
		drawLine(dst, x, min(x+4, x1), y, clr)
	}
}

func drawWavyUnderline(dst *ebiten.Image, x0, x1, y float32, clr color.Color) {
	var path vector.Path
	path.MoveTo(x0, y)
	up := true
	for x := x0 + 2; x <= x1; x += 2 {
		dy := float32(1)
		if up {
			dy = -1
		}
		path.LineTo(min(x, x1), y+dy)
		up = !up
	}
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{
		ColorScale: colorScale(clr),
	})
}

func colorScale(clr color.Color) ebiten.ColorScale {
	var scale ebiten.ColorScale
	scale.ScaleWithColor(clr)
	return scale
}

func (t *Terminal) drawableText(cell *uv.Cell, visible blinkState) bool {
	if cell == nil || cell.IsZero() || cell.Width <= 0 || cell.Content == " " {
		return false
	}
	if cell.Style.Attrs&uv.AttrConceal != 0 {
		return false
	}
	return t.blinkAllows(cell.Style, visible)
}

func (t *Terminal) blinkAllows(style uv.Style, visible blinkState) bool {
	if style.Attrs&uv.AttrRapidBlink != 0 {
		return visible.rapid
	}
	if style.Attrs&uv.AttrBlink != 0 {
		return visible.slow
	}
	return true
}

func (t *Terminal) face(style uv.Style) text.Face {
	bold := style.Attrs&uv.AttrBold != 0
	italic := style.Attrs&uv.AttrItalic != 0
	switch {
	case bold && italic:
		return t.faces.boldItalic
	case bold:
		return t.faces.bold
	case italic:
		return t.faces.italic
	default:
		return t.faces.regular
	}
}

func (t *Terminal) foreground(style uv.Style) color.Color {
	fg, _ := t.colors(style)
	return fg
}

func (t *Terminal) colors(style uv.Style) (fg color.Color, bg color.Color) {
	fg = style.Fg
	if fg == nil {
		fg = t.defaultForeground
	}
	bg = style.Bg
	if bg == nil {
		bg = t.defaultBackground
	}

	if style.Attrs&uv.AttrReverse != 0 {
		if style.Bg != nil {
			fg, bg = bg, fg
		} else {
			bg = fg
			fg = black
		}
	}

	if style.Attrs&uv.AttrFaint != 0 {
		fg = faintColor{Color: fg}
	}
	return fg, bg
}

type faintColor struct {
	color.Color
}

func (c faintColor) RGBA() (r, g, b, a uint32) {
	r, g, b, a = c.Color.RGBA()
	return r * 55 / 100, g * 55 / 100, b * 55 / 100, a * 55 / 100
}

func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

type textRunStyle struct {
	face text.Face
	fg   color.Color
}

func (s textRunStyle) equal(other textRunStyle) bool {
	return s.face == other.face && sameColor(s.fg, other.fg)
}

type blinkState struct {
	slow  bool
	rapid bool
}

func blinkVisible() blinkState {
	now := time.Now()
	return blinkState{
		slow:  now.UnixMilli()/500%2 == 0,
		rapid: now.UnixMilli()/250%2 == 0,
	}
}

func reportMalformedANSI(view string) {
	parser := ansi.GetParser()
	defer ansi.PutParser(parser)

	var state ansi.State
	for offset := 0; offset < len(view); {
		seq, width, n, next := ansi.DecodeSequence(view[offset:], state, parser)
		if n == 0 {
			fmt.Fprintf(os.Stderr, "shrimpgloss: malformed ANSI sequence at byte %d\n", offset)
			return
		}
		if width == 0 && parser.Command() == 0 && isEscapeSequence(seq) {
			fmt.Fprintf(os.Stderr, "shrimpgloss: malformed ANSI sequence at byte %d: %q\n", offset, seq)
		}
		offset += n
		state = next
	}
	if state != ansi.NormalState {
		fmt.Fprintln(os.Stderr, "shrimpgloss: incomplete ANSI sequence at end of view")
	}
}

func isEscapeSequence(seq string) bool {
	return ansi.HasEscPrefix(seq) ||
		ansi.HasCsiPrefix(seq) ||
		ansi.HasOscPrefix(seq) ||
		ansi.HasDcsPrefix(seq) ||
		ansi.HasApcPrefix(seq) ||
		ansi.HasSosPrefix(seq) ||
		ansi.HasPmPrefix(seq)
}
