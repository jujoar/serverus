package window

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Hotkeys are the global shortcuts offered, the default first. Each takes two
// modifiers, so that none is pressed by chance, and none is Windows' own.
var Hotkeys = []string{"Ctrl+Alt+S", "Ctrl+Alt+G", "Ctrl+Shift+F9", "Alt+Shift+S", "Ctrl+Alt+Shift+S"}

var (
	// ErrHotkeyTaken means that another program has the shortcut.
	ErrHotkeyTaken = errors.New("another program is using the shortcut")
	// ErrHotkeyUnsupported means that there are no global shortcuts here.
	ErrHotkeyUnsupported = errors.New("global shortcuts need Windows")
	errHotkeyUnknown     = errors.New("unknown shortcut")
)

// The modifiers of RegisterHotKey.
const (
	modAlt, modControl, modShift = 0x1, 0x2, 0x4
	modNoRepeat                  = 0x4000 // holding the keys presses it once
)

// parseHotkey is the modifiers and virtual key of one of Hotkeys.
func parseHotkey(name string) (mods, key uint32, err error) {
	if !slices.Contains(Hotkeys, name) {
		return 0, 0, errHotkeyUnknown
	}
	parts := strings.Split(name, "+")
	for _, modifier := range parts[:len(parts)-1] {
		mods |= map[string]uint32{"Ctrl": modControl, "Alt": modAlt, "Shift": modShift}[modifier]
	}
	last := parts[len(parts)-1]
	if number, isFunction := strings.CutPrefix(last, "F"); isFunction && number != "" {
		n, err := strconv.Atoi(number)
		const f1 = 0x70
		return mods, uint32(f1 + n - 1), err
	}
	return mods, uint32(last[0]), nil // a letter's virtual key is its capital
}
