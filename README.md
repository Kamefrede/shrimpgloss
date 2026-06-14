<img src="./shrimpgloss.png" alt="ShrimpGloss Logo" width="200" height="200">

Shrimpgloss renders Lip Gloss-style terminal strings into Ebitengine images.

It is for games and tools that want terminal UI layout, ANSI color, and Bubble-style components inside an Ebitengine scene. The caller still owns the Ebitengine game loop, images, transforms, shaders, and composition.

## Status

This project is early. The terminal renderer works, and the first component pass is in place. The API is still small on purpose.

Current packages:

- `terminal` renders ANSI/Lip Gloss strings into an `*ebiten.Image`.
- `components` contains Ebitengine-friendly ports of common terminal UI widgets.
- `examples` contains native and WASM examples.

## Renderer

Create a terminal, set an ANSI string, and draw it into an image you own.

```go
term, err := terminal.New(terminal.Options{
	Columns: 80,
	Rows:    24,
})
if err != nil {
	return err
}

term.SetView(lipgloss.NewStyle().
	Foreground(lipgloss.Color("#8be9fd")).
	Render("hello from shrimpgloss"))

term.Draw(dst)
```

`Draw(dst)` draws at the origin and does not clear `dst`. Clear, move, scale, rotate, or composite the destination image with normal Ebitengine code.

The renderer uses Ultraviolet for ANSI-to-cell parsing and Ebitengine `text/v2` for drawing. The default font is Terminus, included with its license.

## Components

Components produce strings. They do not draw directly to Ebitengine images. This keeps the boundary simple:

1. Components update from Ebitengine input.
2. Components return styled text.
3. The terminal renderer turns that text into pixels.

The component sampler wires up key bindings, help, paginator, spinner, timer, stopwatch, cursor, progress, viewport, table, textinput, textarea, and list.

The game kit example shows game UI pieces: dialogue, menus, toasts, logs, meters, minimaps, inventory, choices, tooltips, tabs, quests, combat logs, scoreboards, cooldowns, and a command palette.

## Examples

Run the renderer proof:

```sh
make example-native
```

Run the component sampler:

```sh
make example-components-native
```

Run the game kit sampler:

```sh
make example-gamekit-native
```

Build the WASM examples:

```sh
make example-wasm
make example-components-wasm
make example-gamekit-wasm
```

## Development

Use the Makefile targets. They are the project contract for local checks.

```sh
make fmt
make build
make lint
```

`make deps` installs the configured lint tool and tidies modules.

## Notes

Shrimpgloss is not a terminal emulator. It adapts terminal-style strings to Ebitengine. If you need game rendering behavior, use Ebitengine directly next to the terminal layer.
