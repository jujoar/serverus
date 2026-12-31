//go:build !windows

package main

import (
	"io"
	"os"
)

// Elsewhere than Windows the standard streams always work.
func useParentConsole(**os.File) {}

func recoveryConsole() (in io.Reader, out io.Writer, done func()) {
	return os.Stdin, os.Stdout, func() {}
}

func showError(string) {}
