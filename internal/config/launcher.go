package config

import "cmp"

// LaunchSettings are the game launcher and global shortcut of this computer,
// both off unless an admin turns them on.
type LaunchSettings struct {
	// LauncherEnabled lets admins start games on this computer from the app.
	LauncherEnabled bool `json:"launcher_enabled,omitempty"`
	// CloneHeroExe and YargExe are the games' programs where they are not found
	// by themselves; empty: the detected ones.
	CloneHeroExe string `json:"clone_hero_exe,omitempty"`
	YargExe      string `json:"yarg_exe,omitempty"`
	// CloneHeroSeen and YargSeen are where a game was last seen running, which
	// finds a portable copy that is in none of the usual places.
	CloneHeroSeen string `json:"clone_hero_seen,omitempty"`
	YargSeen      string `json:"yarg_seen,omitempty"`
	// HotkeyEnabled registers Hotkey, which shows and hides the window.
	HotkeyEnabled bool   `json:"hotkey_enabled,omitempty"`
	Hotkey        string `json:"hotkey,omitempty"` // such as "Ctrl+Alt+S"; empty: the default
}

// DefaultHotkey is the shortcut of a computer that has chosen none.
const DefaultHotkey = "Ctrl+Alt+S"

// HotkeyName is Hotkey with its default applied.
func (s LaunchSettings) HotkeyName() string { return cmp.Or(s.Hotkey, DefaultHotkey) }
