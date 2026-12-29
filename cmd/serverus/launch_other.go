//go:build !windows

package main

// Single-instance detection and opening the browser are Windows only.
func claimInstance(string) (release func(), running bool, err error) {
	return func() {}, false, nil
}

var openBrowser func(url string)
