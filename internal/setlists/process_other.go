//go:build !windows

package setlists

// GameRunning is only known on Windows.
func GameRunning() bool { return false }

// YargRunning is only known on Windows.
func YargRunning() bool { return false }
