package downcharter

import (
	"cmp"
	"encoding/binary"
	"slices"
)

// Order of inserted events sharing a tick.
const (
	rankNoteOff = iota
	rankSysexOff
	rankSysexOn
	rankNoteOn
)

type insert struct {
	tick int64
	rank int
	raw  []byte
}

// newEvents builds the events of one generated level.
func (d *midiDoc) newEvents(inst Instrument, level Level, notes []genNote) []insert {
	base := levelBase[level]
	source, _ := d.inst[inst].source()
	useSysex := d.track[inst].sysexOpen[source] || !d.track[inst].enhanced

	var out []insert
	note := func(pitch int, from, to int64) {
		out = append(out,
			insert{from, rankNoteOn, []byte{0x90, byte(pitch), 100}},
			insert{to, rankNoteOff, []byte{0x80, byte(pitch), 0}})
	}
	sysex := func(tick int64, on byte, rank int) {
		out = append(out, insert{tick, rank, []byte{0xf0, 8, 'P', 'S', 0, 0, sysexByte(level), sysexOpen, on, 0xf7}})
	}
	for i, n := range notes {
		length := n.length
		if length == 0 {
			length = max(1, d.file.res/16)
			if i+1 < len(notes) {
				length = min(length, notes[i+1].tick-n.tick)
			}
		}
		end := n.tick + length
		switch {
		case n.mask != openNote:
			for f := range 5 {
				if n.mask&(1<<f) != 0 {
					note(base+f, n.tick, end)
				}
			}
		case useSysex:
			note(base, n.tick, end)
			sysex(n.tick, 1, rankSysexOn)
			sysex(end, 0, rankSysexOff)
		default:
			note(base-1, n.tick, end)
		}
		if n.force {
			marker := base + 6 // force strum
			if n.hopo {
				marker = base + 5
			}
			note(marker, n.tick, end)
		}
	}
	return out
}

// stray reports leftover markers of a level that is about to be written.
func stray(e midiEvent, levels map[Level][]genNote) bool {
	if pitch, _, ok := e.noteEdge(); ok {
		for l := range levels {
			if p := int(pitch); p == levelBase[l]+5 || p == levelBase[l]+6 {
				return true
			}
		}
	}
	if diff, _, _, ok := phaseShift(e); ok {
		for l := range levels {
			if diff == sysexByte(l) {
				return true
			}
		}
	}
	return false
}

func appendVLQ(b []byte, v int64) []byte {
	for shift := 21; shift > 0; shift -= 7 {
		if v >= 1<<shift {
			b = append(b, byte(v>>shift)|0x80)
		}
	}
	return append(b, byte(v&0x7f))
}

// writeTrack merges the new events into a track, keeping the original event
// bytes and restoring a status byte where running status would break.
func writeTrack(events []midiEvent, drop func(midiEvent) bool, inserts []insert) []byte {
	slices.SortStableFunc(inserts, func(a, b insert) int {
		return cmp.Or(cmp.Compare(a.tick, b.tick), cmp.Compare(a.rank, b.rank))
	})
	body := []byte{}
	var last int64
	emit := func(tick int64, parts ...[]byte) {
		body = appendVLQ(body, tick-last)
		last = tick
		for _, p := range parts {
			body = append(body, p...)
		}
	}
	next, prevOriginal := 0, -1
	flush := func(before int64) {
		for ; next < len(inserts) && inserts[next].tick < before; next++ {
			emit(inserts[next].tick, inserts[next].raw)
			prevOriginal = -1
		}
	}
	for i, e := range events {
		if isEndOfTrack(e) {
			flush(1 << 62)
			emit(max(e.tick, last), e.raw)
			break
		}
		if drop(e) {
			continue
		}
		flush(e.tick) // originals precede new events of the same tick
		if e.running && prevOriginal != i-1 {
			emit(e.tick, []byte{e.status}, e.raw)
		} else {
			emit(e.tick, e.raw)
		}
		prevOriginal = i
	}
	out := binary.BigEndian.AppendUint32([]byte("MTrk"), uint32(len(body)))
	return append(out, body...)
}

// render rewrites only the edited track chunks.
func (d *midiDoc) render(gen [2]map[Level][]genNote) ([]byte, error) {
	var out []byte
	for ci, c := range d.file.chunks {
		raw := c.raw
		for inst := range gen {
			if len(gen[inst]) == 0 || d.track[inst].chunk != ci {
				continue
			}
			var inserts []insert
			for l := Hard; l <= Easy; l++ {
				inserts = append(inserts, d.newEvents(Instrument(inst), l, gen[inst][l])...)
			}
			raw = writeTrack(c.events, func(e midiEvent) bool { return stray(e, gen[inst]) }, inserts)
		}
		out = append(out, raw...)
	}
	return append(out, d.file.tail...), nil
}
