// Package main runs the renderer-only Shrimpgloss proof.
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"image/png"
	"log"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muesli/termenv"

	"kamefrede.xyz/shrimpgloss/terminal"
)

//go:embed ebiten.png
var ebitenPNG []byte

const (
	screenWidth  = 960
	screenHeight = 540
	mascotScale  = 5
)

type game struct {
	term      *terminal.Terminal
	termLayer *ebiten.Image
	mascot    *ebiten.Image
	ticks     int
}

func main() {
	lipgloss.SetColorProfile(termenv.TrueColor)

	term, err := terminal.New(terminal.Options{
		Columns: 54,
		Rows:    17,
	})
	if err != nil {
		log.Fatal(err)
	}

	mascot, err := loadMascot()
	if err != nil {
		log.Fatal(err)
	}

	g := &game{
		term:      term,
		termLayer: ebiten.NewImage(term.PixelWidth(), term.PixelHeight()),
		mascot:    mascot,
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Shrimpgloss renderer proof")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

func (g *game) Update() error {
	g.ticks++
	g.term.SetView(g.view())
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 18, G: 20, B: 26, A: 255})
	drawBackdrop(screen, g.ticks)

	var mascotOpts ebiten.DrawImageOptions
	b := g.mascot.Bounds()
	cx := float64(b.Dx()) / 2
	cy := float64(b.Dy()) / 2
	mascotOpts.GeoM.Translate(-cx, -cy)
	mascotOpts.GeoM.Scale(mascotScale, mascotScale)
	mascotOpts.GeoM.Rotate(float64(g.ticks) * 0.018)
	mascotOpts.GeoM.Translate(screenWidth/2, screenHeight/2)
	screen.DrawImage(g.mascot, &mascotOpts)

	g.termLayer.Clear()
	g.term.Draw(g.termLayer)

	var termOpts ebiten.DrawImageOptions
	termOpts.GeoM.Translate(
		float64((screenWidth-g.term.PixelWidth())/2),
		float64((screenHeight-g.term.PixelHeight())/2),
	)
	screen.DrawImage(g.termLayer, &termOpts)
}

func (g *game) Layout(int, int) (int, int) {
	return screenWidth, screenHeight
}

func (g *game) view() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#ffb86c")).
		Render("Shrimpgloss")

	badge := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#10131a")).
		Background(lipgloss.Color("#8be9fd")).
		Bold(true).
		Render(" renderer proof ")

	label := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#9aa3b2")).
		Render

	value := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f8f8f2")).
		Render

	accent := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#bd93f9")).
		Underline(true).
		Render

	warn := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ff79c6")).
		Strikethrough(true).
		Render

	barWidth := 28
	phase := (math.Sin(float64(g.ticks)*0.06) + 1) / 2
	filled := int(phase * float64(barWidth))
	bar := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50fa7b")).
		Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#44475a")).
			Render(strings.Repeat("░", barWidth-filled))

	lines := []string{
		title + " " + badge,
		"",
		label("input") + "      " + value("Lip Gloss ANSI string"),
		label("bridge") + "     " + value("Ultraviolet cells"),
		label("drawing") + "    " + value("Ebitengine text/v2"),
		label("layering") + "   " + accent("transparent terminal over game graphics"),
		"",
		label("foreground") + " " + lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b")).Render("green") + "  " +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#ff5555")).Bold(true).Render("bold red") + "  " +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#f1fa8c")).Italic(true).Render("italic yellow"),
		label("decor") + "      " + accent("underline") + "  " + warn("strike") + "  " +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd")).Blink(true).Render("blink"),
		label("reverse") + "    " + lipgloss.NewStyle().Reverse(true).Render(" visible inverse "),
		"",
		label("game phase") + " " + bar + fmt.Sprintf(" %3.0f%%", phase*100),
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4")).Render("Spaces stay transparent; the rotating image is game-owned."),
	}
	return strings.Join(lines, "\n")
}

func loadMascot() (*ebiten.Image, error) {
	img, err := png.Decode(bytes.NewReader(ebitenPNG))
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}

func drawBackdrop(screen *ebiten.Image, ticks int) {
	for i := 0; i < 12; i++ {
		x := float32((i*91 + ticks/2) % screenWidth)
		y := float32(48 + (i*37)%430)
		alpha := uint8(30 + i%4*12)
		vector.FillCircle(screen, x, y, 36+float32(i%3*14), color.RGBA{R: 80, G: 250, B: 123, A: alpha}, true)
	}
}
