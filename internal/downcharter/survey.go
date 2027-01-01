package downcharter

import (
	"errors"
	"io"
	"strings"

	"serverus/internal/sng"
	"serverus/internal/songini"
)

// SurveyVersion changes whenever Survey may answer differently for the same files.
const SurveyVersion = Version*100 + 1

// Part is one instrument of a song and the difficulties it has notes on.
type Part struct {
	// Name is as the search sources have it: guitar, drums, guitarghl and so on.
	Name   string
	Levels []Level // hardest first; none for vocals
}

// Overview is what a song has charted.
type Overview struct {
	Parts       []Part
	Generatable bool // Generate would write something
}

// The instruments, in the order they are listed.
var partNames = []string{"guitar", "guitarcoop", "rhythm", "bass", "drums", "keys",
	"guitarghl", "guitarcoopghl", "rhythmghl", "bassghl", "vocals"}

type found map[string]*[4]bool

func (f found) part(name string) *[4]bool {
	if f[name] == nil {
		f[name] = &[4]bool{}
	}
	return f[name]
}

// anyLayout opens a .sng the generator would not rewrite, so that it is listed.
func anyLayout(r io.ReaderAt, size int64) (*sngFile, error) {
	pkg, err := sng.Open(r, size)
	if err != nil {
		return nil, err
	}
	return &sngFile{pkg, r}, nil
}

// Survey reads what a song has charted. Generatable is decided by running the
// generator itself, so the two cannot disagree. It only reads.
func Survey(songPath string) (Overview, error) {
	var out Overview
	src, err := load(songPath)
	strict := err == nil
	if errors.Is(err, ErrUnsupported) {
		src, err = loadWith(songPath, anyLayout)
	}
	if err != nil {
		return out, err
	}
	parts := found{}
	for _, f := range src.files {
		presence(f, src.opts, parts)
	}
	for _, name := range partNames {
		levels, ok := parts[name]
		if !ok {
			continue
		}
		part := Part{Name: name}
		for l := Expert; l <= Easy; l++ {
			if levels[l] {
				part.Levels = append(part.Levels, l)
			}
		}
		out.Parts = append(out.Parts, part)
	}
	if strict {
		result, err := src.generate(songPath, nil)
		out.Generatable = err == nil && len(result.Changes) > 0
	}
	return out, nil
}

// presence adds what one notes file has to parts. Guitar and bass are as the
// generator reads them, if it can.
func presence(f notesFile, o options, parts found) {
	own := found{}
	if isMIDI(f.name) {
		midiPresence(f.data, own)
	} else {
		chartPresence(f.data, own)
	}
	if doc, err := parseNotes(f.name, f.data, o); err == nil {
		_, charts := doc.charts()
		for inst := range charts {
			name := Instrument(inst).String()
			delete(own, name)
			for l := Expert; l <= Easy; l++ {
				if len(charts[inst].levels[l]) > 0 {
					own.part(name)[l] = true
				}
			}
		}
	}
	for name, levels := range own {
		all := parts.part(name)
		for l := range levels {
			all[l] = all[l] || levels[l]
		}
	}
}

// The instrument of each .chart section name, after the difficulty.
var chartParts = map[string]string{
	"Single": "guitar", "DoubleGuitar": "guitarcoop", "DoubleRhythm": "rhythm", "DoubleBass": "bass",
	"Drums": "drums", "Keyboard": "keys", "GHLGuitar": "guitarghl", "GHLCoop": "guitarcoopghl",
	"GHLRhythm": "rhythmghl", "GHLBass": "bassghl",
}

// playableNote reports whether a .chart note number is a note rather than a flag.
func playableNote(part, number string) bool {
	switch {
	case part == "drums":
		return len(number) == 1 && number[0] >= '0' && number[0] <= '5' || number == "32"
	case strings.HasSuffix(part, "ghl"):
		return len(number) == 1 && strings.Contains("0123478", number)
	}
	return len(number) == 1 && strings.Contains("012347", number)
}

// chartPresence is lenient: a line it cannot read is passed over.
func chartPresence(data []byte, parts found) {
	part, level := "", Expert
	for line := range strings.Lines(songini.Decode(data)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			part = ""
			for l := Expert; l <= Easy; l++ {
				if rest, ok := strings.CutPrefix(line[1:len(line)-1], l.String()); ok {
					part, level = chartParts[rest], l
				}
			}
			continue
		}
		if part == "" {
			continue
		}
		_, value, _ := strings.Cut(line, "=")
		if f := strings.Fields(value); len(f) > 1 && f[0] == "N" && playableNote(part, f[1]) {
			parts.part(part)[level] = true
		}
	}
}

// The instrument of each .mid track name.
var midiParts = map[string]string{
	"PART GUITAR": "guitar", "T1 GEMS": "guitar", "PART GUITAR COOP": "guitarcoop", "PART RHYTHM": "rhythm",
	"PART BASS": "bass", "PART DRUMS": "drums", "PART KEYS": "keys", "PART GUITAR GHL": "guitarghl",
	"PART GUITAR COOP GHL": "guitarcoopghl", "PART RHYTHM GHL": "rhythmghl", "PART BASS GHL": "bassghl",
	"PART VOCALS": "vocals", "HARM1": "vocals",
}

// midiPresence finds nothing in a .mid that cannot be read.
func midiPresence(data []byte, parts found) {
	file, err := readMIDI(data)
	if err != nil {
		return
	}
	for _, c := range file.chunks {
		name, ok := midiParts[c.name]
		if !ok {
			continue
		}
		// The notes of each level, around its base number.
		low, high := 0, 4
		switch {
		case name == "drums":
			high = 5
		case strings.HasSuffix(name, "ghl"):
			low = -2
		}
		for _, e := range c.events {
			pitch, on, ok := e.noteEdge()
			if !ok || !on {
				continue
			}
			if name == "vocals" {
				parts.part(name)
				break
			}
			for l, base := range levelBase {
				if at := int(pitch) - base; at >= low && at <= high {
					parts.part(name)[l] = true
				}
			}
		}
	}
}
