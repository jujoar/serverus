package providers

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"serverus/internal/sngmeta"
)

var apostrophes = strings.NewReplacer("'", "", "’", "", "`", "")

// Fold reduces a name to its lowercased words. Marks in brackets stay words, so
// that a "2x Bass" chart is not taken for the plain one.
func Fold(name string) string {
	name = strings.ToLower(strings.TrimSpace(sngmeta.StripTags(name)))
	words := strings.FieldsFunc(apostrophes.Replace(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
	if len(words) == 0 { // a title such as "?" is all there is
		return name
	}
	return strings.Join(words, " ")
}

// What a music service adds to a title to tell releases apart.
const releaseWords = `(feat|ft|featuring|with|from|remaster|remastered|version|edit|mix|mono|stereo|live|single|anniversary|bonus track)\b`

var (
	bracketedRelease = regexp.MustCompile(`(?i)\s*[(\[][^()\[\]]*\b` + releaseWords + `[^()\[\]]*[)\]]`)
	dashedRelease    = regexp.MustCompile(`(?i)\s+[-–—]\s+[^-–—]*\b` + releaseWords + `.*$`)
)

// CleanTitle drops what tells one release of a song from another, such as
// "(feat. X)" or "- 2011 Remaster". "(Don't Fear) The Reaper" stays whole.
func CleanTitle(title string) string {
	clean := strings.TrimSpace(dashedRelease.ReplaceAllString(bracketedRelease.ReplaceAllString(title, ""), ""))
	if clean == "" {
		return strings.TrimSpace(title)
	}
	return clean
}

// MatchKey is equal for two charts that are the same one for all that a search
// tells: artist, title, charter, and each instrument's rating and difficulties.
// It is "" when any of that is unknown, as such a chart must not be merged.
func MatchKey(r SearchResult) string {
	artist, title, charter := Fold(r.Artist), Fold(r.Title), Fold(r.Charter)
	if artist == "" || title == "" || charter == "" || charter == "unknown charter" {
		return ""
	}
	var parts []string
	expertOnly := true
	for _, in := range r.Instruments {
		if in.Name == "vocals" {
			parts = append(parts, "vocals")
			continue
		}
		if in.Intensity == nil || len(in.Tracks) == 0 {
			return ""
		}
		var levels []string
		for _, track := range in.Tracks {
			levels = append(levels, track.Difficulty)
			expertOnly = expertOnly && track.Difficulty == "expert"
		}
		slices.Sort(levels)
		parts = append(parts, fmt.Sprintf("%s:%d:%s", in.Name, *in.Intensity, strings.Join(levels, ",")))
	}
	if len(parts) == 0 || (len(parts) == 1 && parts[0] == "vocals") {
		return ""
	}
	slices.Sort(parts)
	return fmt.Sprintf("%s|%s|%s|%t|%s", artist, title, charter, expertOnly, strings.Join(parts, ";"))
}
