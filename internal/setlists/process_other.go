//go:build !windows

package setlists

// GameRunning is only known on Windows.
func GameRunning() bool { return false }
