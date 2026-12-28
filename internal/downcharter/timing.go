package downcharter

import (
	"cmp"
	"fmt"
	"slices"
)

// tempo lasts from tick on; one quarter note is num/den microseconds.
type tempo struct{ tick, us, num, den int64 }

type signature struct{ tick, num, beat, den int64 }

// timeMap converts ticks to microseconds and to measure positions.
type timeMap struct {
	res    int64
	tempos []tempo
	sigs   []signature
}

// newTimeMap sorts the raw tempo and signature changes and adds the defaults.
// defTempo is the num/den pair of 120 BPM in the source format.
func newTimeMap(res int64, tempos []tempo, sigs []signature, defTempo tempo) (*timeMap, error) {
	if res <= 0 || res > 1<<20 {
		return nil, fmt.Errorf("bad resolution %d", res)
	}
	tm := &timeMap{res: res}
	slices.SortStableFunc(tempos, func(a, b tempo) int { return cmp.Compare(a.tick, b.tick) })
	slices.SortStableFunc(sigs, func(a, b signature) int { return cmp.Compare(a.tick, b.tick) })

	defTempo.tick = 0
	tm.tempos = []tempo{defTempo}
	for _, t := range tempos {
		if t.num <= 0 || t.den <= 0 || t.tick < 0 || t.tick > maxTick || t.num/t.den > 600_000_000 {
			return nil, fmt.Errorf("bad tempo at tick %d", t.tick)
		}
		last := &tm.tempos[len(tm.tempos)-1]
		if t.tick == last.tick {
			t.us = last.us
			*last = t
			continue
		}
		t.us = last.us + (t.tick-last.tick)*last.num/(last.den*res)
		tm.tempos = append(tm.tempos, t)
	}

	tm.sigs = []signature{{num: 4, den: 4, beat: res}}
	for _, s := range sigs {
		if s.num <= 0 || s.num > 255 || s.den <= 0 || s.den > 128 || s.tick < 0 || s.tick > maxTick {
			return nil, fmt.Errorf("bad time signature at tick %d", s.tick)
		}
		if s.beat = 4 * res / s.den; s.beat == 0 {
			return nil, fmt.Errorf("%w: time signature finer than the resolution", ErrUnsupported)
		}
		if last := &tm.sigs[len(tm.sigs)-1]; s.tick == last.tick {
			*last = s
		} else {
			tm.sigs = append(tm.sigs, s)
		}
	}
	return tm, nil
}

// upTo returns the index of the last item starting at or before x.
func upTo[T any](items []T, x int64, tick func(T) int64) int {
	i, found := slices.BinarySearchFunc(items, x, func(t T, x int64) int { return cmp.Compare(tick(t), x) })
	if !found {
		i--
	}
	return max(i, 0)
}

// us returns the time of tick x in microseconds.
func (tm *timeMap) us(x int64) int64 {
	t := tm.tempos[upTo(tm.tempos, x, func(t tempo) int64 { return t.tick })]
	return t.us + (x-t.tick)*t.num/(t.den*tm.res)
}

// position locates a tick within its measure.
type position struct {
	m, measure, pulse int64 // offset in measure, measure length, pulse length
	compound          bool
}

func (tm *timeMap) sigIndex(x int64) int {
	return upTo(tm.sigs, x, func(s signature) int64 { return s.tick })
}

func (tm *timeMap) position(x int64) position {
	s := tm.sigs[tm.sigIndex(x)]
	p := position{measure: s.num * s.beat, pulse: s.beat}
	if s.den == 8 && (s.num == 6 || s.num == 9 || s.num == 12) {
		p.compound, p.pulse = true, 3*s.beat
	}
	p.m = (x - s.tick) % p.measure
	return p
}

// nextMeasure returns the start of the measure after the one starting at x.
func (tm *timeMap) nextMeasure(x int64) int64 {
	i := tm.sigIndex(x)
	s := tm.sigs[i]
	next := x + s.num*s.beat
	if i+1 < len(tm.sigs) {
		next = min(next, tm.sigs[i+1].tick)
	}
	return next
}
