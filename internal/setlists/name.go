package setlists

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Ext is what Clone Hero's setlist files are called.
const Ext = ".setlist"

// MaxNameRunes is the longest name a setlist may have.
const MaxNameRunes = 80

// The longest file name, without its extension, in bytes of UTF-8.
const maxStemBytes = 180

// CleanName trims a setlist's name; false if it cannot be used as one.
func CleanName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	ok := name != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= MaxNameRunes &&
		!strings.ContainsFunc(name, unicode.IsControl)
	return name, ok
}

// Names Windows keeps for devices, also with an extension.
func reserved(stem string) bool {
	stem, _, _ = strings.Cut(strings.ToUpper(stem), ".")
	stem = strings.TrimRight(stem, " ")
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	number, ok := strings.CutPrefix(stem, "COM")
	if !ok {
		number, ok = strings.CutPrefix(stem, "LPT")
	}
	return ok && utf8.RuneCountInString(number) == 1 && strings.ContainsAny(number, "123456789¹²³")
}

// FileName is the file a setlist of this name is written to: a plain name inside
// the folder whatever the setlist is called. From n 2 up it is told apart from
// others of the same name as "name (n)".
func FileName(name string, n int) string {
	stem := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, strings.ToValidUTF8(name, "_"))
	for len(stem) > maxStemBytes {
		_, size := utf8.DecodeLastRuneInString(stem)
		stem = stem[:len(stem)-size]
	}
	// Windows drops trailing dots and spaces; leading dots would hide the file.
	stem = strings.Trim(stem, " .")
	if stem == "" {
		stem = "Setlist"
	}
	if reserved(stem) {
		stem = "_" + stem
	}
	if n > 1 {
		stem += " (" + strconv.Itoa(n) + ")"
	}
	return stem + Ext
}

// How many setlists of one name are told apart.
const maxSameName = 99

// namedFor reports whether file is one of the names of a setlist called name.
func namedFor(file, name string) bool {
	for n := 1; n <= maxSameName; n++ {
		if strings.EqualFold(file, FileName(name, n)) {
			return true
		}
	}
	return false
}
