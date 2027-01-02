//go:build !windows

package osk

// Native is nil: only Windows has a keyboard to bring up.
func Native() System { return nil }
