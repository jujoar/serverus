package doctor

import (
	"bytes"
	"strings"
)

// The chart files: Clone Hero's two and YARG's notes.midi, then UltraStar's
// notes.txt, which only YARG plays.
var chartNames = []string{"notes.chart", "notes.mid", "notes.midi", "notes.txt"}

func isNotes(name string) bool {
	for _, chart := range chartNames {
		if strings.EqualFold(name, chart) {
			return true
		}
	}
	return false
}

// isGameNotes is isNotes without notes.txt, a name any folder may hold: such a
// file alone does not make a folder a song.
func isGameNotes(name string) bool { return isNotes(name) && !strings.EqualFold(name, "notes.txt") }

// ultraStar reports whether a text file is an UltraStar chart, which gives its
// tempo in a header line.
func ultraStar(data []byte) bool {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	for line := range bytes.Lines(data) {
		if len(line) > 5 && bytes.EqualFold(line[:5], []byte("#BPM:")) {
			return true
		}
	}
	return false
}
