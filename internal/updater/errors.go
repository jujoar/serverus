package updater

import (
	"errors"
	"io/fs"
)

// Codes name what went wrong, for the UI to say it in the user's language.
const (
	CodeBusy        = "update_busy"
	CodeInProgress  = "update_in_progress"
	CodeUpToDate    = "update_up_to_date"
	CodeUnsupported = "update_unsupported"
	CodeNetwork     = "update_network"
	CodeRateLimited = "update_rate_limited"
	CodeBadRelease  = "update_bad_release" // an asset or its checksum is missing
	CodeChecksum    = "update_checksum"
	CodeDiskFull    = "update_disk_full"
	CodeNotWritable = "update_not_writable"
	CodeInstaller   = "update_installer"
	CodeFailed      = "update_failed"
)

// Error is a failure with its code.
type Error struct {
	Code string
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

func coded(code string, err error) error { return &Error{code, err} }

// Code is the code of err.
func Code(err error) string {
	var e *Error
	switch {
	case errors.As(err, &e):
		return e.Code
	case errors.Is(err, fs.ErrPermission):
		return CodeNotWritable
	}
	return CodeFailed
}
