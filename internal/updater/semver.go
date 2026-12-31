package updater

import (
	"slices"
	"strconv"
	"strings"
)

// semver is MAJOR.MINOR.PATCH; pre marks a pre-release, which comes before the
// release of the same numbers.
type semver struct {
	core [3]int
	pre  bool
}

// parseVersion reads "1.2.0" or "v1.2.0", ignoring build metadata.
func parseVersion(s string) (v semver, ok bool) {
	s, _, _ = strings.Cut(strings.TrimPrefix(s, "v"), "+")
	s, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(s, ".")
	if len(parts) != 3 || (hasPre && pre == "") {
		return v, false
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 31)
		if err != nil {
			return v, false
		}
		v.core[i] = int(n)
	}
	v.pre = hasPre
	return v, true
}

// newer reports whether version a is later than b; false if either is no version.
func newer(a, b string) bool {
	x, okX := parseVersion(a)
	y, okY := parseVersion(b)
	if !okX || !okY {
		return false
	}
	if c := slices.Compare(x.core[:], y.core[:]); c != 0 {
		return c > 0
	}
	return !x.pre && y.pre
}
