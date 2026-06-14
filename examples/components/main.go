// Package main runs a Shrimpgloss component sampler.
package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/muesli/termenv"

	"kamefrede.xyz/shrimpgloss/components/cursor"
	"kamefrede.xyz/shrimpgloss/components/help"
	"kamefrede.xyz/shrimpgloss/components/key"
	"kamefrede.xyz/shrimpgloss/components/list"
	"kamefrede.xyz/shrimpgloss/components/paginator"
	"kamefrede.xyz/shrimpgloss/components/progress"
	"kamefrede.xyz/shrimpgloss/components/spinner"
	"kamefrede.xyz/shrimpgloss/components/stopwatch"
	"kamefrede.xyz/shrimpgloss/components/table"
	"kamefrede.xyz/shrimpgloss/components/textarea"
	"kamefrede.xyz/shrimpgloss/components/textinput"
	"kamefrede.xyz/shrimpgloss/components/timer"
	"kamefrede.xyz/shrimpgloss/components/viewport"
	"kamefrede.xyz/shrimpgloss/terminal"
)

const (
	screenWidth  = 1180
	screenHeight = 900
)

type game struct {
	term      *terminal.Terminal
	termLayer *ebiten.Image

	help      help.Model
	pager     paginator.Model
	spinner   spinner.Model
	timer     timer.Model
	stopwatch stopwatch.Model
	cursor    cursor.Model
	progress  progress.Model
	viewport  viewport.Model
	table     table.Model
	input     textinput.Model
	textarea  textarea.Model
	list      list.Model

	toggleHelp key.Binding
	nextFocus  key.Binding
	focusIndex int
	ticks      int
}

func main() {
	lipgloss.SetColorProfile(termenv.TrueColor)

	term, err := terminal.New(terminal.Options{
		Columns: 72,
		Rows:    42,
	})
	if err != nil {
		log.Fatal(err)
	}

	g := newGame(term)
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Shrimpgloss components")
	opts := &ebiten.RunGameOptions{
		ApplePressAndHoldEnabled: true,
	}
	if err := ebiten.RunGameWithOptions(g, opts); err != nil {
		log.Fatal(err)
	}
}

func newGame(term *terminal.Terminal) *game {
	pager := paginator.New(5)
	toggleHelp := key.New("?", "toggle help", ebiten.KeySlash).WithMods(key.ModShift)
	nextFocus := key.New("tab", "next focus", ebiten.KeyTab)

	timer := timer.New(90 * time.Second)
	timer.Start()
	stopwatch := stopwatch.New()
	stopwatch.Start()

	vp := viewport.New(38, 4)
	vp.SetContent(strings.Join([]string{
		"Viewport clips ANSI-aware strings.",
		"Use ↑/↓/←/→ or hjkl to scroll.",
		"Long line: Shrimpgloss components render strings into the terminal renderer.",
		"Viewport state stays separate from Ebitengine drawing.",
		"Tables compose viewport, key bindings, and styled rows.",
	}, "\n"))

	tbl := table.New(
		[]table.Column{
			{Title: "Component", Width: 14},
			{Title: "State", Width: 10},
			{Title: "Notes", Width: 24},
		},
		[][]string{
			{"key", "ready", "Ebiten bindings"},
			{"help", "ready", "short/full views"},
			{"viewport", "ready", "ANSI clipping"},
			{"table", "ready", "selectable rows"},
			{"textinput", "draft", "exp/textinput backed"},
		},
		5,
	)

	input := textinput.New(24)
	input.Placeholder = "type here"

	area := textarea.New(38, 3)
	area.Placeholder = "multiline text"

	ls := list.New(54, 5, []list.Item{
		{Title: "key", Description: "Ebiten-first bindings with repeat"},
		{Title: "help", Description: "compact and expanded help"},
		{Title: "viewport", Description: "scrollable ANSI text"},
		{Title: "table", Description: "selectable rows over viewport"},
		{Title: "textinput", Description: "single-line exp/textinput field"},
		{Title: "textarea", Description: "multiline exp/textinput field"},
		{Title: "list", Description: "filterable paged list"},
	})

	g := &game{
		term:      term,
		termLayer: ebiten.NewImage(term.PixelWidth(), term.PixelHeight()),
		help: help.New(
			[]key.Binding{nextFocus, pager.Prev, pager.Next, toggleHelp},
			[][]key.Binding{{nextFocus}, {pager.Prev, pager.Next}, {toggleHelp}},
		),
		pager:      pager,
		spinner:    spinner.New(),
		timer:      timer,
		stopwatch:  stopwatch,
		cursor:     cursor.New(),
		progress:   progress.New(32),
		viewport:   vp,
		table:      tbl,
		input:      input,
		textarea:   area,
		list:       ls,
		toggleHelp: toggleHelp,
		nextFocus:  nextFocus,
	}
	g.applyFocus()
	return g
}

func (g *game) Update() error {
	g.ticks++
	g.spinner.Update()
	g.timer.Update()
	g.stopwatch.Update()
	g.cursor.Update()

	if g.toggleHelp.JustPressed() {
		g.help.ShowAll = !g.help.ShowAll
	}
	if g.nextFocus.JustPressed() {
		g.focusIndex = (g.focusIndex + 1) % 6
		g.applyFocus()
	}
	g.updateMouseFocus()

	g.pager.Update()
	g.viewport.Update()
	g.table.Update()
	if err := g.input.Update(g.textInputBounds()); err != nil {
		return err
	}
	if err := g.textarea.Update(g.textareaBounds()); err != nil {
		return err
	}
	if err := g.list.Update(g.listInputBounds()); err != nil {
		return err
	}

	phase := (math.Sin(float64(g.ticks)*0.035) + 1) / 2
	g.progress.SetPercent(phase)
	g.term.SetView(g.view(phase))
	return nil
}

func (g *game) applyFocus() {
	g.pager.SetFocus(g.focusIndex == 0)
	g.viewport.SetFocus(g.focusIndex == 1)
	g.table.SetFocus(g.focusIndex == 2)
	g.input.SetFocus(g.focusIndex == 3)
	g.textarea.SetFocus(g.focusIndex == 4)
	g.list.SetFocus(g.focusIndex == 5)
}

func (g *game) updateMouseFocus() {
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	x, y := ebiten.CursorPosition()
	pt := image.Pt(x, y)
	switch {
	case pt.In(g.textInputBounds()):
		g.focusIndex = 3
	case pt.In(g.textareaBounds()):
		g.focusIndex = 4
	case pt.In(g.listBounds()):
		g.focusIndex = 5
	default:
		return
	}
	g.applyFocus()
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 18, G: 20, B: 26, A: 255})
	g.termLayer.Clear()
	g.term.Draw(g.termLayer)

	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(
		float64((screenWidth-g.term.PixelWidth())/2),
		float64((screenHeight-g.term.PixelHeight())/2),
	)
	screen.DrawImage(g.termLayer, &opts)
}

func (g *game) Layout(int, int) (int, int) {
	return screenWidth, screenHeight
}

func (g *game) textInputBounds() image.Rectangle {
	return g.cellRect(12, 8, 28, 1)
}

func (g *game) textareaBounds() image.Rectangle {
	return g.cellRect(0, 10, 42, 3)
}

func (g *game) listInputBounds() image.Rectangle {
	return g.cellRect(0, 39, 56, 1)
}

func (g *game) listBounds() image.Rectangle {
	return g.cellRect(0, 27, 56, 8)
}

func (g *game) cellRect(col, row int, cols, rows int) image.Rectangle {
	x := (screenWidth-g.term.PixelWidth())/2 + col*g.term.CellWidth()
	y := (screenHeight-g.term.PixelHeight())/2 + row*g.term.CellHeight()
	return image.Rect(x, y, x+cols*g.term.CellWidth(), y+rows*g.term.CellHeight())
}

func (g *game) focusName() string {
	switch g.focusIndex {
	case 0:
		return "paginator"
	case 1:
		return "viewport"
	case 2:
		return "table"
	case 3:
		return "textinput"
	case 4:
		return "textarea"
	case 5:
		return "list"
	default:
		return ""
	}
}

func (g *game) view(phase float64) string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#ffb86c")).
		Render("Shrimpgloss Components")

	label := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#9aa3b2")).
		Width(12).
		Render

	value := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f8f8f2")).
		Render

	mode := "compact"
	if g.help.ShowAll {
		mode = "expanded"
	}

	cursorText := g.cursor.View("x")

	lines := []string{
		title,
		"",
		label("spinner") + g.spinner.View() + " " + value("loading assets"),
		label("paginator") + g.pager.View() + value(fmt.Sprintf(" page %d/%d", g.pager.Page+1, g.pager.Pages)),
		label("timer") + g.timer.View(),
		label("stopwatch") + g.stopwatch.View(),
		label("cursor") + value("input") + cursorText,
		label("progress") + g.progress.View(),
		label("textinput") + g.input.View(),
		label("textarea") + "\n" + g.textarea.View(),
		"",
		label("focus") + value(g.focusName()),
		"",
		label("viewport") + "\n" + g.viewport.View(),
		"",
		label("table") + "\n" + g.table.View(),
		"",
		label("list") + "\n" + g.list.View(),
		"",
		value(fmt.Sprintf("sample phase %.2f", phase)),
		"",
		label("help") + value(mode),
		g.help.View(),
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272a4")).
			Render(strings.Join([]string{
				"Components produce strings.",
				"The renderer owns cells.",
				"Ebiten owns the game loop.",
			}, " ")),
	}
	return strings.Join(lines, "\n")
}
