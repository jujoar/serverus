//go:build !windows

package window

// Host has no window to show outside Windows.
type Host struct{}

// New returns a Host whose Open always fails.
func New(Options) *Host { return &Host{} }

// Available reports whether Open can work on this system.
func Available() bool { return false }

// Open fails with ErrNoRuntime.
func (*Host) Open(string, bool, func(error)) error { return ErrNoRuntime }

// Showing reports no window.
func (*Host) Showing() (open, fullscreen bool) { return false, false }

// SetHotkey holds no shortcut, and fails for one with ErrHotkeyUnsupported.
func (*Host) SetHotkey(name string, _ func()) error {
	if name == "" {
		return nil
	}
	return ErrHotkeyUnsupported
}

// Retreat has no window to hide.
func (*Host) Retreat() bool { return false }

// Close does nothing.
func (*Host) Close() {}
