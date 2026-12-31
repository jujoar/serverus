//go:build !windows

package server

import "os/exec"

// noConsole matters only on Windows.
func noConsole(*exec.Cmd) {}
