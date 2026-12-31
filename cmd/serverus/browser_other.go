//go:build !windows

package main

// Opening a browser is Windows only, whatever the mode.
func opener(launchMode) func(url string) { return openBrowser }
