//go:build !windows

package launcher

import "errors"

// The games are started on Windows only.
func start(string, []string) error { return errors.New("starting games needs Windows") }

func focus([]uint32) bool { return false }

func fixedDrives() []string { return nil }
