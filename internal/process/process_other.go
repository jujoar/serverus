//go:build !windows

// Package process finds the programs running on this computer.
package process

import "errors"

// IDs finds nothing: processes are only looked for on Windows.
func IDs(string) ([]uint32, error) { return nil, nil }

// Path knows no process outside Windows.
func Path(uint32) (string, error) { return "", errors.New("process paths need Windows") }
