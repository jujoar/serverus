package window

import "testing"

func TestParseHotkey(t *testing.T) {
	for name, want := range map[string][2]uint32{
		"Ctrl+Alt+S":       {modControl | modAlt, 'S'},
		"Ctrl+Alt+G":       {modControl | modAlt, 'G'},
		"Ctrl+Shift+F9":    {modControl | modShift, 0x78},
		"Alt+Shift+S":      {modAlt | modShift, 'S'},
		"Ctrl+Alt+Shift+S": {modControl | modAlt | modShift, 'S'},
	} {
		mods, key, err := parseHotkey(name)
		if err != nil || mods != want[0] || key != want[1] {
			t.Errorf("%s: %#x %#x, %v", name, mods, key, err)
		}
	}
	for _, name := range []string{"", "S", "F9", "Win+L", "Ctrl+Alt+Delete", "ctrl+alt+s"} {
		if _, _, err := parseHotkey(name); err == nil {
			t.Errorf("%q accepted", name)
		}
	}
	for _, name := range Hotkeys {
		if _, _, err := parseHotkey(name); err != nil {
			t.Errorf("offered %q: %v", name, err)
		}
	}
}
