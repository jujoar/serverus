package downcharter

import (
	"cmp"
	"slices"
)

// Grid classes, ordered so that thinning visits them from the lowest.
const (
	classSub = iota
	classTriplet
	classSixteenth
	classEighth
	classBeat
	classStrong
	classDownbeat
)

var classWeight = [7]int{100, 200, 300, 450, 650, 800, 1000}

// info is what selection and remapping need to know about one source event.
type info struct {
	us            int64
	weight, class int
	phrase        int  // index of the musical phrase
	first, forced bool // starts a phrase; first of a Star Power phrase
	trill         int  // alternating-run id, 0 if none
}

func near(a, b, tol int64) bool { return a-b <= tol && b-a <= tol }

// ternaryPulses returns the start ticks of the pulses played in thirds.
func ternaryPulses(tm *timeMap, src []event) map[int64]bool {
	tol := tm.res / 48
	thirds, halves := map[int64]bool{}, map[int64]bool{}
	for _, e := range src {
		p := tm.position(e.tick)
		b, start := p.m%p.pulse, e.tick-p.m%p.pulse
		if near(b, p.pulse/3, tol) || near(b, 2*p.pulse/3, tol) {
			thirds[start] = true
		}
		if near(b, p.pulse/4, tol) || near(b, p.pulse/2, tol) || near(b, 3*p.pulse/4, tol) {
			halves[start] = true
		}
	}
	for start := range halves {
		delete(thirds, start)
	}
	return thirds
}

// classify returns the grid class of a tick (spec 3.2).
func classify(tm *timeMap, tick int64, ternary map[int64]bool) int {
	tol := tm.res / 48
	p := tm.position(tick)
	P := p.pulse
	n, i, b := p.measure/P, p.m/P, p.m%P
	is := func(v int64) bool { return near(b, v, tol) }
	tern := p.compound || ternary[tick-b]
	switch {
	case p.m <= tol || p.m >= p.measure-tol:
		return classDownbeat
	case b <= tol && i == (n+1)/2 && (n == 2 || n >= 4):
		return classStrong
	case b <= tol || b >= P-tol:
		return classBeat
	case !tern && is(P/2), tern && is(2*P/3), p.compound && is(P/3):
		return classEighth
	case !tern && (is(P/4) || is(3*P/4)), p.compound && (is(P/6) || is(P/2) || is(5*P/6)):
		return classSixteenth
	case is(P/3) || is(2*P/3):
		return classTriplet
	}
	return classSub
}

// firstAt returns the index of the first event at or after tick.
func firstAt(src []event, tick int64) int {
	i, _ := slices.BinarySearchFunc(src, tick, func(e event, t int64) int { return cmp.Compare(e.tick, t) })
	return i
}

// analyze computes times, phrases, weights, forced events and trill runs.
func analyze(tm *timeMap, src []event, star []span) []info {
	in := make([]info, len(src))
	ternary := ternaryPulses(tm, src)
	for i, e := range src {
		in[i].us = tm.us(e.tick)
		in[i].class = classify(tm, e.tick, ternary)
		if i == 0 {
			in[i].first = true
			continue
		}
		in[i].phrase = in[i-1].phrase
		if e.tick-src[i-1].tick >= 2*tm.res && in[i].us-in[i-1].us >= 800_000 {
			in[i].first = true
			in[i].phrase++
		}
	}
	starEdge := make([]bool, len(src))
	for _, s := range star {
		lo := firstAt(src, s.start)
		hi := firstAt(src, max(s.end, s.start+1)) - 1
		if lo <= hi {
			in[lo].forced, starEdge[lo], starEdge[hi] = true, true, true
		}
	}
	for i, e := range src {
		w := classWeight[in[i].class]
		if in[i].first {
			w += 250
		}
		if i == len(src)-1 || in[i+1].first {
			w += 150
		}
		if starEdge[i] {
			w += 120
		}
		if e.length >= tm.res {
			w += 80
		}
		if i > 0 && e.mask != src[i-1].mask {
			w += 40
		}
		in[i].weight = w
	}
	markTrills(src, in)
	return in
}

// markTrills numbers the runs of six or more events alternating two shapes fast.
func markTrills(src []event, in []info) {
	fast := func(i int) bool { return in[i].us-in[i-1].us < 200_000 }
	id := 0
	for start := 0; start+1 < len(src); {
		end := start + 1
		if src[end].mask != src[start].mask && fast(end) {
			for end+1 < len(src) && src[end+1].mask == src[end-1].mask && fast(end+1) {
				end++
			}
		}
		if end-start+1 >= 6 {
			id++
			for i := start; i <= end; i++ {
				in[i].trill = id
			}
			start = end + 1
		} else {
			start++
		}
	}
}
