//go:build !windows

package main

import "serverus/internal/window"

// Opening a browser is Windows only, whatever the mode.
func opener(*window.Host) func(launchMode) func(url string) {
	return func(launchMode) func(url string) { return openBrowser }
}
