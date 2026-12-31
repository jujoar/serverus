package recycle

import (
	"fmt"
	"strings"
)

// Drive types of GetDriveTypeW. Only a fixed drive is sure to have a bin:
// Windows destroys what is deleted from a network share or a USB stick.
const driveFixed = 3

// maxPath is the longest path the shell can move; longer ones it may destroy.
const maxPath = 260

// volume is what decides whether a drive keeps what is deleted from it.
type volume struct {
	driveType uint32
	disabled  bool  // "remove files immediately" is set, for the drive or by policy
	capacity  int64 // of the bin, in bytes; 0 if unknown
}

// isUNC reports whether path names a network share: \\server\share, or its
// \\?\UNC\ form.
func isUNC(path string) bool {
	path = strings.ReplaceAll(path, "/", `\`)
	if rest, ok := strings.CutPrefix(path, `\\?\`); ok {
		return len(rest) >= 4 && strings.EqualFold(rest[:4], `UNC\`)
	}
	return strings.HasPrefix(path, `\\`)
}

// accepts returns why size bytes deleted from v would not be kept, or nil.
func (v volume) accepts(size int64) error {
	switch {
	case v.driveType != driveFixed:
		return fmt.Errorf("%w: not a local fixed drive", ErrUnavailable)
	case v.disabled:
		return fmt.Errorf("%w: it is turned off in Windows", ErrUnavailable)
	case v.capacity > 0 && size > v.capacity:
		return fmt.Errorf("%w: the song is larger than the bin", ErrUnavailable)
	}
	return nil
}
