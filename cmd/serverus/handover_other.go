//go:build !windows

package main

// Single-instance handover is Windows only.
func signalRunning(int, string) bool { return false }

func listenForOpen(int, func(string)) (stop func()) { return func() {} }

// Handing the foreground on is Windows only.
func allowNextForeground() {}
