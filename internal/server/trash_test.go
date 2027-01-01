package server

import (
	"os"
	"testing"

	"serverus/internal/recycle"
)

// Tests must leave the real Recycle Bin alone.
func TestMain(m *testing.M) {
	recycle.Trash = os.RemoveAll
	defaultScorePath = func() string { return "" }
	defaultYargBase = func() string { return "" }
	defaultLauncher = idleLauncher
	os.Exit(m.Run())
}
