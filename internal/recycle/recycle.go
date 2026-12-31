// Package recycle removes songs: to the Windows Recycle Bin, or for good if the
// user chose that.
package recycle

import (
	"errors"
	"os"
)

var (
	// ErrUnavailable means Windows would destroy the files instead of keeping
	// them, so nothing was deleted.
	ErrUnavailable = errors.New("the Recycle Bin is not available for this drive or song")
	// ErrFailed means Windows could not move the files, for one because a
	// program has one of them open.
	ErrFailed = errors.New("could not move to the Recycle Bin")
)

// Trash moves path to the Recycle Bin. Tests replace it, so that they leave the
// real one alone.
var Trash = moveToBin

// Remove deletes the file or folder at path. Unless permanent is set it goes to
// the Recycle Bin, and stays where it is if that is not possible.
func Remove(path string, permanent bool) error {
	if permanent {
		return os.RemoveAll(path) // removes links inside without following them
	}
	return Trash(path)
}
