package downcharter

import (
	"cmp"
	"slices"
)

// limits are the per-level playability bounds (spec 3.4).
type limits struct {
	gapUS      int64 // minimum onset gap
	budget     int64 // notes per 1000 seconds
	sustainDiv int64 // sustain gap is resolution/sustainDiv
}

var levelLimits = [4]limits{
	Hard:   {150_000, 5500, 8},
	Medium: {280_000, 3000, 4},
	Easy:   {480_000, 1600, 4},
}

// selectEvents picks the onsets of one level among cands, which are ascending
// indexes into the source events.
func selectEvents(tm *timeMap, src []event, in []info, cands []int, level Level) []int {
	order := slices.Clone(cands)
	slices.SortStableFunc(order, func(a, b int) int {
		if in[a].forced != in[b].forced {
			if in[a].forced {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(in[b].weight, in[a].weight), cmp.Compare(a, b))
	})
	g := levelLimits[level].gapUS
	clear := func(a, b int) bool {
		need := g
		if level == Hard && in[a].trill != 0 && in[a].trill == in[b].trill {
			need = 2 * g
		}
		d := in[a].us - in[b].us
		return max(d, -d) >= need
	}
	var kept []int
	for _, c := range order {
		at, _ := slices.BinarySearch(kept, c)
		if !in[c].forced {
			if at > 0 && !clear(kept[at-1], c) || at < len(kept) && !clear(kept[at], c) {
				continue
			}
		}
		kept = slices.Insert(kept, at, c)
	}
	return thin(tm, src, in, kept, levelLimits[level].budget)
}

// segments returns the start ticks of runs of whole measures lasting at least
// two seconds, followed by the end tick. A short tail joins the last segment.
func segments(tm *timeMap, last int64) []int64 {
	bounds := []int64{0}
	x := int64(0)
	for x <= last {
		x = tm.nextMeasure(x)
		if tm.us(x)-tm.us(bounds[len(bounds)-1]) >= 2_000_000 {
			bounds = append(bounds, x)
		}
	}
	if bounds[len(bounds)-1] != x {
		if len(bounds) > 1 {
			bounds[len(bounds)-1] = x
		} else {
			bounds = append(bounds, x)
		}
	}
	return bounds
}

// budgetFor is ceil(budget * duration) for a segment.
func budgetFor(tm *timeMap, budget, from, to int64) int {
	ms := (tm.us(to) - tm.us(from)) / 1000
	return int((budget*ms + 999_999) / 1_000_000)
}

func protected(i info) bool { return i.class == classDownbeat || i.first || i.forced }

// thin drops the least important events of every segment over the density budget.
func thin(tm *timeMap, src []event, in []info, kept []int, budget int64) []int {
	if len(kept) == 0 {
		return kept
	}
	bounds := segments(tm, src[kept[len(kept)-1]].tick)
	drop := make(map[int]bool)
	k := 0
	for s := 0; s+1 < len(bounds); s++ {
		start := k
		for k < len(kept) && src[kept[k]].tick < bounds[s+1] {
			k++
		}
		seg := kept[start:k]
		count, limit := len(seg), budgetFor(tm, budget, bounds[s], bounds[s+1])
		for class := classSub; class <= classStrong && count > limit; class++ {
			for _, step := range []int{2, 1} {
				if count <= limit {
					break
				}
				var victims []int
				for _, i := range seg {
					if !drop[i] && in[i].class == class && !protected(in[i]) {
						victims = append(victims, i)
					}
				}
				for v := step - 1; v < len(victims); v += step {
					drop[victims[v]] = true
					count--
				}
			}
		}
	}
	return slices.DeleteFunc(kept, func(i int) bool { return drop[i] })
}
