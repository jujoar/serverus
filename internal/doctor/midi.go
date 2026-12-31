package doctor

import (
	"encoding/binary"
	"slices"
)

// The instrument of a .mid track by its name.
var midiParts = map[string]string{
	"PART GUITAR": "guitar", "T1 GEMS": "guitar", "PART BASS": "bass", "PART RHYTHM": "rhythm",
	"PART GUITAR COOP": "guitarcoop", "PART DRUMS": "drums", "PART REAL_DRUMS_PS": "drums",
	"PART KEYS": "keys", "PART GUITAR GHL": "guitarghl", "PART BASS GHL": "bassghl",
	"PART RHYTHM GHL": "rhythmghl", "PART GUITAR COOP GHL": "guitarcoopghl", "PART VOCALS": "vocals",
}

// The lowest pitch of the notes of each difficulty; each takes nine.
var midiLevels = map[string]byte{"easy": 58, "medium": 70, "hard": 82, "expert": 94}

// readMidi adds the tracks of a .mid, and reports whether it has vocals, which
// come with lyrics. It stops quietly at anything it cannot follow.
func readMidi(data []byte, found parts) (lyrics bool) {
	if len(data) < 14 || string(data[:4]) != "MThd" {
		return false
	}
	pos := 8 + int(binary.BigEndian.Uint32(data[4:]))
	for pos >= 0 && pos+8 <= len(data) {
		length := int(binary.BigEndian.Uint32(data[pos+4:]))
		isTrack := string(data[pos:pos+4]) == "MTrk"
		pos += 8
		end := min(pos+max(length, 0), len(data))
		if isTrack {
			name, pitches := readTrack(data[pos:end])
			if instrument := midiParts[name]; instrument != "" {
				lyrics = lyrics || instrument == "vocals"
				if instrument == "vocals" {
					found.add(instrument, "")
				}
				for level, low := range midiLevels {
					if instrument != "vocals" && slices.ContainsFunc(pitches, func(p byte) bool {
						return p >= low && p < low+9
					}) {
						found.add(instrument, level)
					}
				}
			}
		}
		pos = end
	}
	return lyrics
}

// readTrack returns a track's name and the pitches it plays, each once.
func readTrack(b []byte) (name string, pitches []byte) {
	var seen [128]bool
	pos, status := 0, byte(0)
	number := func() (n int) { // variable length, as MIDI writes it
		for pos < len(b) {
			c := b[pos]
			pos++
			n = n<<7 | int(c&0x7f)
			if c < 0x80 || n > len(b) {
				break
			}
		}
		return n
	}
	for pos < len(b) {
		number() // delta time
		if pos >= len(b) {
			break
		}
		if b[pos] >= 0x80 {
			status = b[pos]
			pos++
		}
		switch {
		case status == 0xff: // meta event
			if pos >= len(b) {
				return name, pitches
			}
			kind := b[pos]
			pos++
			n := min(number(), len(b)-pos)
			if kind == 0x03 && name == "" {
				name = string(b[pos : pos+n])
			}
			pos += n
		case status == 0xf0 || status == 0xf7: // system exclusive
			pos += min(number(), len(b)-pos)
		case status >= 0xc0 && status < 0xe0: // one data byte
			pos++
		case status >= 0x80:
			if pos+1 < len(b) && status&0xf0 == 0x90 && b[pos+1] > 0 && b[pos] < 128 && !seen[b[pos]] {
				seen[b[pos]] = true
				pitches = append(pitches, b[pos])
			}
			pos += 2
		default: // data without a status
			return name, pitches
		}
	}
	return name, pitches
}
