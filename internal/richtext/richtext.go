// Package richtext removes the markup that charters put in song.ini for Clone
// Hero to color and style names, so that the names read as text elsewhere.
package richtext

import (
	"regexp"
	"strings"
)

// The tags of Unity's rich text, without the angle brackets.
const names = `(?:color|size|sup|sub|b|i|u|s)`

// No space may follow "<", so that "a < b > c" stays as it is.
var tags = regexp.MustCompile(`(?i)` +
	`</?` + names + `(?:\s*=[^<>]*|\s*)/?>` + // <b>, </color>, <color=#ff0000>
	`|<#[0-9a-f]{3,8}>` + // TextMeshPro's short color
	`|<(?:color|size)\s*=\s*[^<>\s]*` + // cut off: <color=orang
	`|</` + names + `\s*$`) // cut off at the end: Name</b

// Strip returns s without rich text tags. Text with none comes back unchanged.
func Strip(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	out := tags.ReplaceAllString(s, "")
	if out == s {
		return s
	}
	return strings.Join(strings.Fields(out), " ")
}
