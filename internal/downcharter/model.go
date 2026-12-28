// Package downcharter generates missing Hard, Medium and Easy 5-fret Guitar and
// Bass charts, as specified in docs/DOWNCHARTER_SPEC.md. Generation is a pure
// function of the input bytes.
package downcharter

import (
	"cmp"
	"errors"
	"math/bits"
	"slices"
)

// Version identifies the algorithm; bump it whenever the output changes.
const Version = 1

const (
	maxNotesSize = 16 << 20
	maxTick      = 1 << 26
	maxEvents    = 100_000 // per difficulty, far above any real chart
)

// ErrUnsupported marks input that is valid enough to read but not to rewrite.
var ErrUnsupported = errors.New("unsupported chart")

// Level is a difficulty, ordered from hardest to easiest.
type Level int

// The four difficulties.
const (
	Expert Level = iota
	Hard
	Medium
	Easy
)

var levelNames = [4]string{"Expert", "Hard", "Medium", "Easy"}

func (l Level) String() string { return levelNames[l] }

// MarshalText renders a level by name.
func (l Level) MarshalText() ([]byte, error) { return []byte(l.String()), nil }

// Instrument is a supported 5-fret instrument.
type Instrument int

// Supported instruments.
const (
	Guitar Instrument = iota
	Bass
)

var (
	instrumentNames = [2]string{"guitar", "bass"}
	chartSuffixes   = [2]string{"Single", "DoubleBass"}
	midiTrackNames  = [2]string{"PART GUITAR", "PART BASS"}
)

func (i Instrument) String() string { return instrumentNames[i] }

// MarshalText renders an instrument by name.
func (i Instrument) MarshalText() ([]byte, error) { return []byte(i.String()), nil }

// Fret masks: bits 0..4 are G R Y B O.
const (
	fretG    uint8 = 1 << 0
	fretB    uint8 = 1 << 3
	fretO    uint8 = 1 << 4
	openNote uint8 = 1 << 5
	fretBits uint8 = 0x1f
)

// span is a half-open tick range.
type span struct{ start, end int64 }

func (s span) has(t int64) bool { return t >= s.start && t < max(s.end, s.start+1) }

// spanSet answers "is this tick in any span" in logarithmic time.
type spanSet []span // sorted by start, not overlapping

func newSpanSet(spans []span) spanSet {
	s := slices.Clone(spans)
	slices.SortFunc(s, func(a, b span) int { return cmp.Compare(a.start, b.start) })
	out := spanSet{}
	for _, v := range s {
		v.end = max(v.end, v.start+1)
		if k := len(out) - 1; k >= 0 && v.start <= out[k].end {
			out[k].end = max(out[k].end, v.end)
		} else {
			out = append(out, v)
		}
	}
	return out
}

func (s spanSet) covers(t int64) bool {
	i, found := slices.BinarySearchFunc(s, t, func(v span, t int64) int { return cmp.Compare(v.start, t) })
	return found || i > 0 && s[i-1].has(t)
}

// event is all notes of one difficulty at one onset.
type event struct {
	tick, length int64
	mask         uint8
	flip         bool // .chart: invert the natural strum/HOPO type
	tap          bool
	forceHOPO    bool // .mid
	forceStrum   bool // .mid
}

// genNote is one generated event.
type genNote struct {
	tick, length int64
	mask         uint8
	hopo, force  bool // force: hopo differs from the natural type
}

func single(mask uint8) bool { return bits.OnesCount8(mask) == 1 }

// lowHigh returns the lowest and highest fret of a mask with at least one fret.
func lowHigh(mask uint8) (int, int) {
	m := mask & fretBits
	return bits.TrailingZeros8(m), bits.Len8(m) - 1
}

// options are the per-song overrides from song.ini or .sng metadata.
type options struct {
	hopo     int64 // explicit HOPO threshold in ticks, 0 if unset
	eighth   bool  // eighthnote_hopo
	cutoff   int64 // explicit .mid sustain cutoff in ticks, -1 if unset
	starNote int   // 103 or 116, 0 to detect
}
