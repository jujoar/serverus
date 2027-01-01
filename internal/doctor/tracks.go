package doctor

import (
	"slices"
	"strconv"
	"strings"

	"serverus/internal/songini"
)

// The instruments in the order they are shown.
var instruments = []string{"guitar", "bass", "rhythm", "guitarcoop", "drums", "keys",
	"guitarghl", "bassghl", "rhythmghl", "guitarcoopghl", "vocals"}

var levels = []string{"expert", "hard", "medium", "easy"}

// The instrument a diff_* setting of a song.ini rates.
var iniParts = map[string]string{
	"diff_guitar": "guitar", "diff_bass": "bass", "diff_rhythm": "rhythm", "diff_guitar_coop": "guitarcoop",
	"diff_drums": "drums", "diff_drums_real": "drums", "diff_keys": "keys", "diff_guitarghl": "guitarghl",
	"diff_bassghl": "bassghl", "diff_rhythm_ghl": "rhythmghl", "diff_guitar_coop_ghl": "guitarcoopghl",
	"diff_vocals": "vocals",
}

// parts collects the difficulties charted for each instrument.
type parts map[string]map[string]bool

func (p parts) add(instrument, level string) {
	if p[instrument] == nil {
		p[instrument] = map[string]bool{}
	}
	if level != "" {
		p[instrument][level] = true
	}
}

// tracks reads what is charted from the notes files. Only a song whose notes
// tell nothing falls back to the ratings of its song.ini, which may claim more.
func tracks(notes map[string][]byte, tags map[string]string) ([]Track, bool) {
	found := parts{}
	lyrics := false
	if data, ok := notes["notes.chart"]; ok {
		lyrics = readChart(songini.Decode(data), found)
	}
	for _, name := range []string{"notes.mid", "notes.midi"} {
		if data, ok := notes[name]; ok {
			lyrics = readMidi(data, found) || lyrics
		}
	}
	if _, ok := notes["notes.txt"]; ok { // UltraStar charts sung lyrics
		found.add("vocals", "")
		lyrics = true
	}
	if len(found) == 0 {
		for key, instrument := range iniParts {
			if v, err := strconv.Atoi(tags[key]); err == nil && v >= 0 {
				found.add(instrument, "")
			}
		}
	}
	list := []Track{}
	for _, instrument := range instruments {
		set, ok := found[instrument]
		if !ok {
			continue
		}
		track := Track{Instrument: instrument, Difficulties: []string{}}
		for _, level := range levels {
			if set[level] {
				track.Difficulties = append(track.Difficulties, level)
			}
		}
		list = append(list, track)
	}
	return list, lyrics
}

// The instrument of a .chart section, after its difficulty.
var chartParts = map[string]string{
	"Single": "guitar", "DoubleGuitar": "guitarcoop", "DoubleBass": "bass", "DoubleRhythm": "rhythm",
	"Drums": "drums", "Keyboard": "keys", "GHLGuitar": "guitarghl", "GHLBass": "bassghl",
	"GHLRhythm": "rhythmghl", "GHLCoop": "guitarcoopghl",
}

// readChart adds the sections of a .chart that hold notes, and reports lyrics.
func readChart(text string, found parts) (lyrics bool) {
	var instrument, level string
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if name, ok := strings.CutPrefix(line, "["); ok {
			instrument, level = "", ""
			name = strings.TrimSuffix(name, "]")
			i := slices.IndexFunc(levels, func(l string) bool {
				return len(name) > len(l) && strings.EqualFold(name[:len(l)], l)
			})
			if i >= 0 {
				level, instrument = levels[i], chartParts[name[len(levels[i]):]]
			}
			continue
		}
		_, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if instrument != "" && strings.HasPrefix(value, "N ") {
			found.add(instrument, level)
		}
		lyrics = lyrics || strings.HasPrefix(value, `E "lyric `)
	}
	return lyrics
}
