package downcharter

import "math/bits"

var spread = [5]int{0, 1, 0, 3, 9}

// reduceHard drops the open part of a chord and narrows it to two frets (spec 4.1).
func reduceHard(mask uint8) uint8 {
	frets := mask & fretBits
	if frets == 0 {
		return openNote
	}
	switch bits.OnesCount8(frets) {
	case 1:
		return frets
	case 2:
		if frets == fretG|fretO {
			return fretG | fretB
		}
		return frets
	}
	lo, hi := lowHigh(frets)
	var best uint8
	bestCost, bestSpread := 1<<30, 0
	for a := lo; a < hi; a++ {
		for b := a + 1; b <= hi; b++ {
			if frets&(1<<a) == 0 || frets&(1<<b) == 0 {
				continue
			}
			s := spread[b-a]
			d := a + b - lo - hi
			if c := s + max(d, -d); c < bestCost || c == bestCost && s < bestSpread {
				best, bestCost, bestSpread = 1<<a|1<<b, c, s
			}
		}
	}
	return best
}

// within reports whether neighbour j of event i exists and is closer than us.
func within(times []int64, i, j int, us int64) bool {
	if j < 0 || j >= len(times) {
		return false
	}
	d := times[j] - times[i]
	return max(d, -d) < us
}

// hardShapes applies the chord and open-note rules of the Hard level.
func hardShapes(src []event, in []info, kept []int) []uint8 {
	reduced, times := make([]uint8, len(kept)), make([]int64, len(kept))
	for k, i := range kept {
		reduced[k], times[k] = reduceHard(src[i].mask), in[i].us
	}
	out := make([]uint8, len(kept))
	for k, m := range reduced {
		for _, j := range []int{k - 1, k + 1} {
			switch {
			case m == openNote:
				if within(times, k, j, 200_000) && reduced[j]&(fretB|fretO) != 0 {
					out[k] = fretG
				}
			case !single(m):
				if within(times, k, j, 180_000) && reduced[j] != m {
					out[k] = m & -m // lowest fret
				}
			}
		}
		if out[k] == 0 {
			out[k] = m
		}
	}
	return out
}

// lowerShapes decides chord widths and kept opens, then remaps the frets.
func lowerShapes(src []event, in []info, kept []int, level Level) []uint8 {
	times := make([]int64, len(kept))
	for k, i := range kept {
		times[k] = in[i].us
	}
	items := make([]item, len(kept))
	for k, i := range kept {
		it := item{p: sourcePosition(src[i].mask), src: src[i].mask, phrase: in[i].phrase}
		alone := !within(times, k, k-1, 400_000) && !within(times, k, k+1, 400_000)
		if level == Medium && alone {
			switch m := reduceHard(src[i].mask); {
			case m == openNote:
				it.kept = true
			case !single(m) && (in[i].class >= classStrong || in[i].first):
				lo, hi := lowHigh(m)
				it.width = min(hi-lo, 2)
			}
		}
		items[k] = it
	}
	lanes := 4
	if level == Easy {
		lanes = 3
	}
	return remap(items, lanes)
}
