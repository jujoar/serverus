package downcharter

import (
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

func randomChart(rng *rand.Rand, chords bool) *chart {
	c := &chart{}
	tick := int64(0)
	for range 50 + rng.IntN(600) {
		m := uint8(1 << rng.IntN(5))
		switch r := rng.IntN(20); {
		case chords && r < 4:
			m |= 1 << rng.IntN(5)
		case chords && r == 4:
			m |= 1<<rng.IntN(5) | 1<<rng.IntN(5)
		case chords && r == 5:
			m = openNote
		}
		e := event{tick: tick, mask: m}
		if rng.IntN(8) == 0 {
			e.length = int64(rng.IntN(900))
		}
		c.levels[Expert] = append(c.levels[Expert], e)
		step := []int64{24, 48, 48, 64, 96, 96, 192, 384}[rng.IntN(8)]
		if rng.IntN(30) == 0 {
			step = 1536
		}
		tick += step
	}
	for s := int64(0); s < tick; s += 4000 {
		c.star = append(c.star, span{s, s + 768})
	}
	return c
}

// TestInvariants asserts invariants 1-8 of spec section 7 on random charts.
func TestInvariants(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	var same, opposite, pairs [4]int
	for run := range 300 {
		chords := run%2 == 0
		c := randomChart(rng, chords)
		tm := mustMap(t, int64(60_000+rng.IntN(180_000)))
		src := c.levels[Expert]
		in := analyze(tm, src, c.star)
		out := generate(tm, c, false, options{cutoff: -1})

		at := map[int64]int{}
		above := map[int64]bool{}
		for i, e := range src {
			at[e.tick], above[e.tick] = i, true
		}
		for _, level := range []Level{Hard, Medium, Easy} {
			notes, limit := out[level], levelLimits[level]
			if len(notes) == 0 {
				t.Fatalf("run %d: %s is empty", run, level)
			}
			ticks := map[int64]bool{}
			var prevSrc uint8
			for k, n := range notes {
				i := at[n.tick]
				ticks[n.tick] = true
				if !above[n.tick] || k > 0 && n.tick <= notes[k-1].tick {
					t.Fatalf("run %d: %s tick %d is new or out of order", run, level, n.tick)
				}
				switch {
				case n.mask == 0, level == Hard && bits.OnesCount8(n.mask) > 2,
					level == Medium && (n.mask&fretO != 0 || bits.OnesCount8(n.mask) > 2 || n.mask == fretG|fretB),
					level == Easy && (!single(n.mask) || n.mask&^0b111 != 0):
					t.Fatalf("run %d: %s shape %06b", run, level, n.mask)
				}
				if k > 0 {
					prev := at[notes[k-1].tick]
					need := limit.gapUS
					if level == Hard && in[i].trill != 0 && in[i].trill == in[prev].trill {
						need *= 2
					}
					if in[i].us-in[prev].us < need && !(in[i].forced && in[prev].forced) {
						t.Fatalf("run %d: %s gap %d us", run, level, in[i].us-in[prev].us)
					}
					// Contour over same-phrase pairs whose source position moves.
					p, pp := sourcePosition(src[i].mask), sourcePosition(src[prev].mask)
					if !chords && level != Hard && in[i].phrase == in[prev].phrase && p != pp {
						pairs[level]++
						switch sign(sourcePosition(n.mask)-sourcePosition(notes[k-1].mask)) * sign(p-pp) {
						case 1:
							same[level]++
						case -1:
							opposite[level]++
						}
					}
					if level != Hard && in[i].phrase == in[prev].phrase && src[i].mask == prevSrc &&
						single(n.mask) == single(notes[k-1].mask) && n.mask != openNote && notes[k-1].mask != openNote &&
						n.mask != notes[k-1].mask {
						t.Fatalf("run %d: %s repeated source changed frets", run, level)
					}
				}
				prevSrc = src[i].mask
				gap := max(1, tm.res/limit.sustainDiv)
				if n.length != 0 && (n.length < tm.res/2 || k+1 < len(notes) && n.tick+n.length > notes[k+1].tick-gap) {
					t.Fatalf("run %d: %s sustain %d at %d", run, level, n.length, n.tick)
				}
			}
			bounds := segments(tm, notes[len(notes)-1].tick)
			for s := 0; s+1 < len(bounds); s++ {
				count, kept := 0, 0
				for _, n := range notes {
					if n.tick >= bounds[s] && n.tick < bounds[s+1] {
						count++
						if protected(in[at[n.tick]]) {
							kept++
						}
					}
				}
				if b := budgetFor(tm, limit.budget, bounds[s], bounds[s+1]); count > max(b, kept) {
					t.Fatalf("run %d: %s segment has %d notes, budget %d", run, level, count, b)
				}
			}
			for _, s := range c.star {
				has := func(tick int64) bool { return s.has(tick) }
				if slices.ContainsFunc(src, func(e event) bool { return has(e.tick) }) &&
					!slices.ContainsFunc(notes, func(n genNote) bool { return has(n.tick) }) {
					t.Fatalf("run %d: %s lost a Star Power phrase", run, level)
				}
			}
			above = ticks
		}
	}
	for level, want := range map[Level]float64{Medium: 0.85, Easy: 0.75} {
		n := float64(pairs[level])
		t.Logf("%s: same %.3f, opposite %.3f over %d pairs", level, float64(same[level])/n, float64(opposite[level])/n, pairs[level])
		if float64(same[level])/n < want || float64(opposite[level])/n > 0.02 {
			t.Errorf("%s contour below the spec", level)
		}
	}
}
