// Package main runs a Shrimpgloss game component sampler.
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
	"github.com/muesli/termenv"

	"kamefrede.xyz/shrimpgloss/components/choice"
	"kamefrede.xyz/shrimpgloss/components/combatlog"
	"kamefrede.xyz/shrimpgloss/components/commandpalette"
	"kamefrede.xyz/shrimpgloss/components/cooldown"
	"kamefrede.xyz/shrimpgloss/components/dialogue"
	"kamefrede.xyz/shrimpgloss/components/gamelog"
	"kamefrede.xyz/shrimpgloss/components/inventory"
	"kamefrede.xyz/shrimpgloss/components/key"
	"kamefrede.xyz/shrimpgloss/components/menu"
	"kamefrede.xyz/shrimpgloss/components/meter"
	"kamefrede.xyz/shrimpgloss/components/minimap"
	"kamefrede.xyz/shrimpgloss/components/questlog"
	"kamefrede.xyz/shrimpgloss/components/scoreboard"
	"kamefrede.xyz/shrimpgloss/components/tabs"
	"kamefrede.xyz/shrimpgloss/components/toast"
	"kamefrede.xyz/shrimpgloss/components/tooltip"
	"kamefrede.xyz/shrimpgloss/terminal"
)

const (
	screenWidth  = 1320
	screenHeight = 900
)

type focusTarget int

const (
	focusMenu focusTarget = iota
	focusDialogue
	focusChoice
	focusTabs
	focusPalette
	focusCount
)

type game struct {
	term      *terminal.Terminal
	termLayer *ebiten.Image

	dialogue  dialogue.Model
	menu      menu.Model
	toasts    toast.Model
	log       gamelog.Model
	hp        meter.Model
	stamina   meter.Model
	minimap   minimap.Model
	inventory inventory.Model
	choice    choice.Model
	tabs      tabs.Model
	quests    questlog.Model
	combat    combatlog.Model
	scores    scoreboard.Model
	cooldown  cooldown.Model
	palette   commandpalette.Model
	tooltip   tooltip.Model

	nextFocus key.Binding
	focus     focusTarget
	ticks     int
}

func main() {
	lipgloss.SetColorProfile(termenv.TrueColor)

	term, err := terminal.New(terminal.Options{
		Columns: 104,
		Rows:    45,
	})
	if err != nil {
		log.Fatal(err)
	}

	g := newGame(term)
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Shrimpgloss game kit")
	opts := &ebiten.RunGameOptions{
		ApplePressAndHoldEnabled: true,
	}
	if err := ebiten.RunGameWithOptions(g, opts); err != nil {
		log.Fatal(err)
	}
}

func newGame(term *terminal.Terminal) *game {
	dialog := dialogue.New(44)
	dialog.Speaker = "Captain"
	dialog.Text = "The east gate is open. Keep the torch high and watch the minimap for new rooms."
	dialog.Choices = []string{"Advance", "Inventory", "Wait"}
	dialog.Reveal = 26

	mainMenu := menu.New(22, []menu.Item{
		{Label: "Start run"},
		{Label: "Inventory"},
		{Label: "Map"},
		{Label: "Arena", Disabled: true},
		{Label: "Settings"},
	})

	toasts := toast.New(26)
	toasts.Push("+12 gold", 4*time.Second)
	toasts.Push("Quest updated", 6*time.Second)

	eventLog := gamelog.New(30, 5)
	eventLog.Add("Opened the east gate.")
	eventLog.Add("Found a copper key.")
	eventLog.Add("A secret wall slides away.")

	hp := meter.New("HP", 100, 20)
	hp.Set(76, 100)
	stamina := meter.New("STA", 60, 20)
	stamina.Set(41, 60)

	mini := minimap.New([]string{
		"#############",
		"#.....#.....#",
		"#.###.#.###.#",
		"#...#...#...#",
		"###.#####.#.#",
		"#.........#.#",
		"#############",
	})
	mini.Player = minimap.Point{X: 5, Y: 3}

	inv := inventory.New(28, 6, []inventory.Item{
		{Name: "Iron sword", Count: 1, Rarity: inventory.Common, Equipped: true},
		{Name: "Moon charm", Count: 1, Rarity: inventory.Rare},
		{Name: "Potion", Count: 3, Rarity: inventory.Uncommon},
		{Name: "Glass key", Count: 1, Rarity: inventory.Epic},
		{Name: "Rope", Count: 2, Rarity: inventory.Common},
		{Name: "Bomb", Count: 2, Rarity: inventory.Uncommon},
	})
	inv.Cursor = 1

	prompt := choice.New("Open the gate?", []string{"Yes", "No", "Look"})
	tabBar := tabs.New([]string{"Map", "Bag", "Quests", "Stats"})
	quests := questlog.New(34, []questlog.Quest{
		{
			Title: "Light the Beacon",
			Objectives: []questlog.Objective{
				{Text: "Find the lens", Done: true},
				{Text: "Reach the tower"},
				{Text: "Ignite the brazier"},
			},
		},
	})

	combat := combatlog.New(34, 5)
	combat.Add(combatlog.Info, "A slime appears.")
	combat.Damage("Hero", "Slime", 8)
	combat.Add(combatlog.Miss, "Slime misses.")
	combat.Add(combatlog.Heal, "Hero recovers 3 HP.")

	scores := scoreboard.New(24, []scoreboard.Row{
		{Name: "Gold", Value: "124"},
		{Name: "Depth", Value: "7"},
		{Name: "Turns", Value: "381"},
	})

	cd := cooldown.New("Dash", 5*time.Second, 14)
	cd.Trigger()

	palette := commandpalette.New(32, 4, []commandpalette.Command{
		{Title: "spawn slime", Description: "debug"},
		{Title: "give gold", Description: "debug"},
		{Title: "toggle rain", Description: "scene"},
		{Title: "open map", Description: "ui"},
		{Title: "heal party", Description: "debug"},
	})

	tip := tooltip.New(28)
	tip.Title = "Moon charm"
	tip.Body = []string{"+2 luck", "Glows near secret doors."}

	g := &game{
		term:      term,
		termLayer: ebiten.NewImage(term.PixelWidth(), term.PixelHeight()),
		dialogue:  dialog,
		menu:      mainMenu,
		toasts:    toasts,
		log:       eventLog,
		hp:        hp,
		stamina:   stamina,
		minimap:   mini,
		inventory: inv,
		choice:    prompt,
		tabs:      tabBar,
		quests:    quests,
		combat:    combat,
		scores:    scores,
		cooldown:  cd,
		palette:   palette,
		tooltip:   tip,
		nextFocus: key.New("tab", "next focus", ebiten.KeyTab),
	}
	g.applyFocus()
	return g
}

func (g *game) Update() error {
	g.ticks++

	if g.nextFocus.JustPressed() {
		g.focus = (g.focus + 1) % focusCount
		g.applyFocus()
	}

	g.dialogue.Update()
	g.menu.Update()
	g.choice.Update()
	g.tabs.Update()
	if err := g.palette.Update(g.paletteInputBounds()); err != nil {
		return err
	}

	g.toasts.Update(time.Now())
	g.cooldown.Update(time.Second / 60)
	if g.cooldown.Ready() && g.ticks%180 == 0 {
		g.cooldown.Trigger()
		g.toasts.Push("Dash ready", 3*time.Second)
	}
	if g.ticks%300 == 0 {
		g.log.Add("The torch sputters.")
		g.combat.Damage("Hero", "Bat", 3)
	}
	if g.menu.Chosen() {
		if item, ok := g.menu.Selected(); ok {
			g.toasts.Push("Menu: "+item.Label, 3*time.Second)
		}
	}
	if g.choice.Chosen() {
		if selected, ok := g.choice.Selected(); ok {
			g.log.Add("Gate choice: " + selected)
		}
	}
	if g.palette.Chosen() {
		if command, ok := g.palette.Selected(); ok {
			g.toasts.Push("Command: "+command.Title, 3*time.Second)
		}
	}

	phase := (math.Sin(float64(g.ticks)*0.04) + 1) / 2
	g.hp.Set(int(math.Round(62+phase*28)), 100)
	g.stamina.Set(int(math.Round(28+phase*24)), 60)
	g.scores.Rows[2].Value = fmt.Sprint(381 + g.ticks/12)

	g.term.SetView(g.view())
	return nil
}

func (g *game) applyFocus() {
	g.menu.SetFocus(g.focus == focusMenu)
	g.dialogue.SetFocus(g.focus == focusDialogue)
	g.choice.SetFocus(g.focus == focusChoice)
	g.tabs.SetFocus(g.focus == focusTabs)
	g.palette.SetFocus(g.focus == focusPalette)
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 12, G: 14, B: 20, A: 255})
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

func (g *game) paletteInputBounds() image.Rectangle {
	return g.cellRect(70, 33, 32, 1)
}

func (g *game) cellRect(col, row int, cols, rows int) image.Rectangle {
	x := (screenWidth-g.term.PixelWidth())/2 + col*g.term.CellWidth()
	y := (screenHeight-g.term.PixelHeight())/2 + row*g.term.CellHeight()
	return image.Rect(x, y, x+cols*g.term.CellWidth(), y+rows*g.term.CellHeight())
}

func (g *game) view() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#ffb86c")).
		Render("Shrimpgloss Game Kit")

	muted := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Render

	top := lipgloss.JoinHorizontal(
		lipgloss.Top,
		g.hp.View(),
		"  ",
		g.stamina.View(),
		"  ",
		g.cooldown.View(),
		"  ",
		muted("focus: "+g.focusName()+"   tab cycles focus"),
	)

	left := g.panel("Status", strings.Join([]string{
		g.tabs.View(),
		"",
		g.minimap.View(),
		"",
		g.scores.View(),
		"",
		g.tooltip.View(),
	}, "\n"), 30)

	middle := g.panel("Actions", strings.Join([]string{
		g.menu.View(),
		"",
		g.inventory.View(),
		"",
		g.choice.View(),
	}, "\n"), 32)

	right := g.panel("Run", strings.Join([]string{
		g.toasts.View(),
		"",
		g.log.View(),
		"",
		g.combat.View(),
		"",
		g.quests.View(),
		"",
		g.palette.View(),
	}, "\n"), 36)

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", middle, "  ", right)

	return strings.Join([]string{
		title,
		top,
		"",
		body,
		"",
		g.dialogue.View(),
	}, "\n")
}

func (g *game) panel(title string, body string, width int) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#44475a")).
		Padding(0, 1).
		Width(width).
		Render(lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#8be9fd")).
			Render(title) + "\n" + body)
}

func (g *game) focusName() string {
	switch g.focus {
	case focusMenu:
		return "menu"
	case focusDialogue:
		return "dialogue"
	case focusChoice:
		return "choice"
	case focusTabs:
		return "tabs"
	case focusPalette:
		return "palette"
	default:
		return ""
	}
}
