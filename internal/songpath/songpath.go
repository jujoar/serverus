// Package songpath renames and moves song folders within a songs directory.
package songpath

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf16"

	"serverus/internal/scanner"
)

// Why a folder cannot be given a new path.
var (
	ErrInvalid    = errors.New("the folder path is not valid")
	ErrExists     = errors.New("something else is already at that path")
	ErrInsideSong = errors.New("the path is inside a song folder")
	ErrTooLong    = errors.New("the path is too long for Windows")
)

const (
	maxName = 255 // UTF-16 units of one name
	maxPath = 260 // of a whole path, with its terminating zero
)

// Characters Windows does not allow in a name, and what takes their place.
var replaced = strings.NewReplacer(":", "-", `"`, "'", "<", "_", ">", "_", "|", "_", "?", "_", "*", "_")

func units(s string) int { return len(utf16.Encode([]rune(s))) }

// reserved reports whether Windows keeps name, with any extension, for a device.
func reserved(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimSpace(base))
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) &&
		base[3] >= '1' && base[3] <= '9'
}

// Clean turns what a person typed into a slash path below the songs directory,
// replacing the characters Windows does not allow. Paths that would leave the
// directory are refused rather than repaired.
func Clean(input string) (string, error) {
	p := strings.ReplaceAll(strings.TrimSpace(input), `\`, "/")
	if p == "" || strings.HasPrefix(p, "/") || (len(p) > 1 && p[1] == ':' && unicode.IsLetter(rune(p[0]))) {
		return "", ErrInvalid
	}
	var parts []string
	for part := range strings.SplitSeq(p, "/") {
		if part == "" {
			continue
		}
		if strings.Trim(part, ". ") == "" { // ".", ".." and their spaced forms
			return "", ErrInvalid
		}
		part = replaced.Replace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, part))
		// Windows drops trailing dots and spaces, so they would not match later.
		part = strings.TrimRight(strings.TrimSpace(part), ". ")
		switch {
		case part == "" || strings.HasPrefix(part, scanner.TempPrefix):
			return "", ErrInvalid
		case units(part) > maxName:
			return "", ErrTooLong
		case reserved(part):
			part += "_"
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return "", ErrInvalid
	}
	return strings.Join(parts, "/"), nil
}
