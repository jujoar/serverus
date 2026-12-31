//go:build !windows

package main

// The system tray is Windows only.
func startTray(string, string, func(string), func()) (stop func()) { return func() {} }
