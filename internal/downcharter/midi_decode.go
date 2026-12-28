package downcharter

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Note numbers: each level is a block of frets starting at levelBase, with the
// open note below it and the force markers above (spec 6.2).
var levelBase = [4]int{96, 84, 72, 60}

const (
	sysexOpen = 1
	sysexTap  = 4
	noteTap   = 104
)

// sysexByte is the Phase Shift difficulty byte of a level.
func sysexByte(l Level) byte { return byte(3 - l) }

type midiNote struct {
	pitch      int
	start, end int64
}

// midiInst is what the writer needs to know about one instrument track.
type midiInst struct {
	chunk     int // index in midiFile.chunks, 0 if absent
	enhanced  bool
	sysexOpen [4]bool // the level uses SysEx for its opens
}

type midiDoc struct {
	file  *midiFile
	tm    *timeMap
	inst  [2]chart
	track [2]midiInst
	warns []string
}

func trackNotes(events []midiEvent) []midiNote {
	var notes []midiNote
	open := map[[2]byte][]int{} // channel and pitch to unfinished notes
	for _, e := range events {
		pitch, on, ok := e.noteEdge()
		if !ok {
			continue
		}
		key := [2]byte{e.status & 0x0f, pitch}
		if on {
			open[key] = append(open[key], len(notes))
			notes = append(notes, midiNote{int(pitch), e.tick, e.tick})
		} else if q := open[key]; len(q) > 0 {
			notes[q[0]].end, open[key] = e.tick, q[1:]
		}
	}
	return notes
}

// phaseShift returns the difficulty, type and state of a Phase Shift SysEx:
// F0 08 'P' 'S' 00 00 dd tt vv F7.
func phaseShift(e midiEvent) (diff, kind byte, on, ok bool) {
	if e.status != 0xf0 || len(e.raw) != 10 || !bytes.Equal(e.raw[1:6], []byte{8, 'P', 'S', 0, 0}) {
		return 0, 0, false, false
	}
	return e.raw[6], e.raw[7], e.raw[8] != 0, true
}

func sysexSpans(events []midiEvent, kind byte, diff byte) []span {
	var out []span
	open := false
	for _, e := range events {
		d, k, on, ok := phaseShift(e)
		if !ok || k != kind || d != diff {
			continue
		}
		if on && !open {
			out, open = append(out, span{e.tick, 1 << 62}), true
		} else if !on && open {
			out[len(out)-1].end, open = e.tick, false
		}
	}
	return out
}

func noteSpans(notes []midiNote, pitch int) []span {
	var out []span
	for _, n := range notes {
		if n.pitch == pitch {
			out = append(out, span{n.start, n.end})
		}
	}
	return out
}

func hasText(events []midiEvent, want string) bool {
	for _, e := range events {
		if e.status != 0xff || e.raw[1] < 1 || e.raw[1] > 7 || e.raw[1] == 3 {
			continue
		}
		_, n := readVLQ(e.raw[2:])
		if text := strings.Trim(string(e.raw[2+n:]), "[] \x00"); text == want {
			return true
		}
	}
	return false
}

// decodeLevel groups the notes of one level into events.
func (d *midiDoc) decodeLevel(inst Instrument, level Level, events []midiEvent, notes []midiNote, o options) []event {
	t := &d.track[inst]
	base := levelBase[level]
	cutoff := d.file.res/3 + 1
	if o.cutoff >= 0 {
		cutoff = o.cutoff
	}
	opens := newSpanSet(append(sysexSpans(events, sysexOpen, 0xff),
		sysexSpans(events, sysexOpen, sysexByte(level))...))
	allTaps := append(sysexSpans(events, sysexTap, 0xff), sysexSpans(events, sysexTap, sysexByte(level))...)
	taps := newSpanSet(append(allTaps, noteSpans(notes, noteTap)...))
	hopo, strum := newSpanSet(noteSpans(notes, base+5)), newSpanSet(noteSpans(notes, base+6))

	var out []event
	tol := d.file.res / 48
	for _, n := range notes {
		var mask uint8
		switch {
		case n.pitch >= base && n.pitch <= base+4:
			mask = 1 << (n.pitch - base)
		case n.pitch == base-1 && t.enhanced:
			mask = openNote
		default:
			continue
		}
		if mask == fretG && opens.covers(n.start) {
			mask = openNote
			t.sysexOpen[level] = true
		}
		length := n.end - n.start
		if length < cutoff {
			length = 0
		}
		// Notes are ordered by start, so only the last event can absorb this one.
		if k := len(out) - 1; k >= 0 && n.start-out[k].tick <= tol {
			out[k].mask |= mask
			out[k].length = max(out[k].length, length)
			continue
		}
		out = append(out, event{
			tick: n.start, length: length, mask: mask,
			tap:       taps.covers(n.start),
			forceHOPO: hopo.covers(n.start), forceStrum: strum.covers(n.start),
		})
	}
	return out
}

func parseMIDI(data []byte, o options) (*midiDoc, error) {
	f, err := readMIDI(data)
	if err != nil {
		return nil, err
	}
	d := &midiDoc{file: f}
	var tempos []tempo
	var sigs []signature
	for ci, c := range f.chunks {
		for _, e := range c.events {
			if e.status != 0xff {
				continue
			}
			switch r := e.raw; {
			case r[1] == 0x51 && len(r) == 6:
				tempos = append(tempos, tempo{tick: e.tick, num: int64(r[3])<<16 | int64(r[4])<<8 | int64(r[5]), den: 1})
			case r[1] == 0x58 && len(r) >= 5:
				if r[4] > 7 {
					return nil, fmt.Errorf("bad time signature")
				}
				sigs = append(sigs, signature{tick: e.tick, num: int64(r[3]), den: 1 << r[4]})
			}
		}
		for inst, name := range midiTrackNames {
			if c.events == nil || c.name != name {
				continue
			}
			if d.track[inst].chunk != 0 {
				return nil, fmt.Errorf("%w: track %q appears twice", ErrUnsupported, name)
			}
			d.track[inst] = midiInst{chunk: ci, enhanced: hasText(c.events, "ENHANCED_OPENS")}
		}
	}
	if d.tm, err = newTimeMap(f.res, tempos, sigs, tempo{num: 500_000, den: 1}); err != nil {
		return nil, err
	}
	for inst := range d.track {
		ci := d.track[inst].chunk
		if ci == 0 {
			continue
		}
		events := f.chunks[ci].events
		notes := trackNotes(events)
		slices.SortStableFunc(notes, func(a, b midiNote) int { return cmp.Compare(a.start, b.start) })
		for l := Expert; l <= Easy; l++ {
			d.inst[inst].levels[l] = d.decodeLevel(Instrument(inst), l, events, notes, o)
		}
		star := o.starNote
		if star == 0 {
			star = 116
			if len(noteSpans(notes, 116)) == 0 {
				star = 103 // older charts mark Star Power with the solo note
			}
		}
		d.inst[inst].star = noteSpans(notes, star)
		if len(noteSpans(notes, noteTap)) > 0 || len(sysexSpans(events, sysexTap, 0xff)) > 0 {
			d.warns = append(d.warns, Instrument(inst).String()+": track-wide tap markers also apply to generated levels")
		}
	}
	return d, nil
}

func (d *midiDoc) charts() (*timeMap, *[2]chart) { return d.tm, &d.inst }

func (d *midiDoc) warnings() []string { return d.warns }
