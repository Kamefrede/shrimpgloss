// Package key provides Ebiten-first key bindings for Shrimpgloss components.
package key

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	defaultRepeatDelay    = 20
	defaultRepeatInterval = 4
)

// Mod is a keyboard modifier mask.
type Mod uint8

// Keyboard modifiers.
const (
	ModShift Mod = 1 << iota
	ModControl
	ModAlt
	ModMeta
)

// Binding describes one logical action and the keys that trigger it.
type Binding struct {
	Keys        []ebiten.Key
	Mods        Mod
	HelpKey     string
	Description string
	Disabled    bool
}

// New creates a binding with help text and one or more Ebiten keys.
func New(helpKey, description string, keys ...ebiten.Key) Binding {
	return Binding{
		Keys:        keys,
		HelpKey:     helpKey,
		Description: description,
	}
}

// WithMods returns a copy of the binding that requires the given modifiers.
func (b Binding) WithMods(mods Mod) Binding {
	b.Mods = mods
	return b
}

// WithDisabled returns a copy of the binding with disabled state set.
func (b Binding) WithDisabled(disabled bool) Binding {
	b.Disabled = disabled
	return b
}

// Enabled reports whether the binding can match input.
func (b Binding) Enabled() bool {
	return !b.Disabled
}

// Help returns the key label and description used by help renderers.
func (b Binding) Help() (string, string) {
	label := b.HelpKey
	if label == "" {
		label = b.KeysString()
	}
	return label, b.Description
}

// KeysString returns a compact comma-separated label for the binding keys.
func (b Binding) KeysString() string {
	parts := make([]string, 0, len(b.Keys))
	for _, k := range b.Keys {
		if name := k.String(); name != "" {
			parts = append(parts, strings.ToLower(name))
		}
	}
	return strings.Join(parts, "/")
}

// Pressed reports whether any binding key is currently pressed.
func (b Binding) Pressed() bool {
	if b.Disabled || !b.modsPressed() {
		return false
	}
	for _, k := range b.Keys {
		if ebiten.IsKeyPressed(k) {
			return true
		}
	}
	return false
}

// JustPressed reports whether any binding key was pressed this update.
func (b Binding) JustPressed() bool {
	if b.Disabled || !b.modsPressed() {
		return false
	}
	for _, k := range b.Keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// Repeated reports whether any binding key was just pressed or auto-repeated.
func (b Binding) Repeated() bool {
	return b.RepeatedWith(defaultRepeatDelay, defaultRepeatInterval)
}

// RepeatedWith reports whether any binding key should fire using repeat timings in ticks.
func (b Binding) RepeatedWith(delay, interval int) bool {
	if b.Disabled || !b.modsPressed() {
		return false
	}
	delay = max(delay, 1)
	interval = max(interval, 1)
	for _, k := range b.Keys {
		duration := inpututil.KeyPressDuration(k)
		if duration == 1 {
			return true
		}
		if duration > delay && (duration-delay)%interval == 0 {
			return true
		}
	}
	return false
}

// Matches reports whether k is one of the binding keys.
func (b Binding) Matches(k ebiten.Key) bool {
	if b.Disabled {
		return false
	}
	for _, key := range b.Keys {
		if key == k {
			return true
		}
	}
	return false
}

func (b Binding) modsPressed() bool {
	if b.Mods&ModShift != 0 && !ebiten.IsKeyPressed(ebiten.KeyShift) {
		return false
	}
	if b.Mods&ModControl != 0 && !ebiten.IsKeyPressed(ebiten.KeyControl) {
		return false
	}
	if b.Mods&ModAlt != 0 && !ebiten.IsKeyPressed(ebiten.KeyAlt) {
		return false
	}
	if b.Mods&ModMeta != 0 && !ebiten.IsKeyPressed(ebiten.KeyMeta) {
		return false
	}
	return true
}
