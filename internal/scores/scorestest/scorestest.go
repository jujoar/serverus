// Package scorestest builds scoredata.bin files for tests.
package scorestest

import (
	"encoding/binary"
	"encoding/hex"

	"serverus/internal/scores"
)

// Entry is one score as the file stores it.
type Entry struct {
	Instrument        uint16
	Difficulty        uint8
	Percent           uint8
	FullCombo         uint8
	Speed             uint16
	Stars             uint8
	Modifiers, Points uint32
}

// Song is one record. MD5 is in hex.
type Song struct {
	MD5     string
	Plays   uint16
	Entries []Entry
}

// Build packs songs into a scoredata.bin of the known version.
func Build(songs ...Song) []byte { return BuildVersion(scores.Version, songs...) }

// BuildVersion is Build with another version number.
func BuildVersion(version uint32, songs ...Song) []byte {
	le := binary.LittleEndian
	out := le.AppendUint32(le.AppendUint32(nil, version), uint32(len(songs)))
	for _, s := range songs {
		id, err := hex.DecodeString(s.MD5)
		if err != nil || len(id) != 16 {
			panic("scorestest: bad MD5 " + s.MD5)
		}
		out = append(append(out, id...), uint8(len(s.Entries)))
		out = append(le.AppendUint16(out, s.Plays), 0)
		for _, e := range s.Entries {
			out = le.AppendUint16(out, e.Instrument)
			out = append(out, e.Difficulty, e.Percent, e.FullCombo)
			out = append(le.AppendUint16(out, e.Speed), e.Stars)
			out = le.AppendUint32(le.AppendUint32(out, e.Modifiers), e.Points)
		}
	}
	return out
}
