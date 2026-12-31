// Package archive checks the chart files that downloads and imports bring, a .zip
// or a .sng, and puts them in a songs folder. Nothing in them can write outside
// it, and nothing is kept of a file that turns out not to be a chart.
package archive

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"

	"serverus/internal/diskspace"
)

// Codes of the errors a person can do something about; the UI words them.
const (
	CodeType     = "import_type" // neither a .zip nor a .sng
	Code7z       = "import_7z"
	CodeRar      = "import_rar"
	CodeRB3Con   = "import_rb3con"
	CodeCorrupt  = "import_corrupt"
	CodeUnsafe   = "import_unsafe"
	CodeTooLarge = "import_too_large"
	CodeNoChart  = "import_no_chart"
	CodeDiskFull = "import_disk_full"
	CodeFailed   = "import_failed"
)

// Error is a failure with its code.
type Error struct {
	Code string
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

func fail(code, message string) error { return &Error{code, errors.New(message)} }

// Code returns the code of err, CodeFailed for one without its own.
func Code(err error) string {
	var coded *Error
	switch {
	case diskspace.IsDiskFull(err):
		return CodeDiskFull
	case errors.As(err, &coded):
		return coded.Code
	}
	return CodeFailed
}

type format int

const (
	formatZip format = iota + 1
	formatSng
)

// Unsupported reports, from the name alone, a format that is known but not read.
func Unsupported(name string) error {
	lower := strings.ToLower(name)
	switch ext := filepath.Ext(lower); {
	case ext == ".7z":
		return fail(Code7z, "7z archives are not supported, only .zip and .sng")
	case ext == ".rar":
		return fail(CodeRar, "RAR archives are not supported, only .zip and .sng")
	case ext == ".rb3con" || strings.HasSuffix(lower, "_rb3con"):
		return fail(CodeRB3Con, "Rock Band files are not supported, only .zip and .sng")
	}
	return nil
}

// sniff tells a file's format by its first bytes, else by its name.
func sniff(head []byte, name string) (format, error) {
	starts := func(magic string) bool { return bytes.HasPrefix(head, []byte(magic)) }
	switch {
	case starts("7z\xbc\xaf\x27\x1c"):
		return 0, Unsupported(".7z")
	case starts("Rar!\x1a\x07"):
		return 0, Unsupported(".rar")
	case starts("CON ") || starts("LIVE"):
		return 0, Unsupported(".rb3con")
	}
	if err := Unsupported(name); err != nil {
		return 0, err
	}
	switch {
	case starts("SNGPKG"):
		return formatSng, nil
	case starts("PK\x03\x04") || starts("PK\x05\x06"):
		return formatZip, nil
	case strings.EqualFold(filepath.Ext(name), ".zip") || strings.EqualFold(filepath.Ext(name), ".sng"):
		return 0, fail(CodeCorrupt, "the file is damaged or not what its name says")
	}
	return 0, fail(CodeType, "only .zip and .sng files can be imported")
}
