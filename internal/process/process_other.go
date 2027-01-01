//go:build !windows

// Package process finds the programs running on this computer.
package process

// IDs finds nothing: processes are only looked for on Windows.
func IDs(string) ([]uint32, error) { return nil, nil }
