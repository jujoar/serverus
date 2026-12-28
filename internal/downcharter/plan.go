package downcharter

// chart is one instrument of a parsed notes file.
type chart struct {
	levels [4][]event // ascending, one event per onset
	star   []span
}

// source returns the difficulty to generate from: Expert, else Hard.
func (c *chart) source() (Level, bool) {
	for _, l := range []Level{Expert, Hard} {
		if len(c.levels[l]) > 0 {
			return l, true
		}
	}
	return 0, false
}

// missing lists the levels below the source without a playable note.
func (c *chart) missing() []Level {
	src, ok := c.source()
	if !ok {
		return nil
	}
	var out []Level
	for l := src + 1; l <= Easy; l++ {
		if len(c.levels[l]) == 0 {
			out = append(out, l)
		}
	}
	return out
}

// hopoThreshold returns the largest onset distance that yields a natural HOPO.
func hopoThreshold(res int64, mid bool, o options) int64 {
	switch {
	case o.hopo > 0:
		return o.hopo
	case o.eighth && mid:
		return res/2 + 1
	case o.eighth:
		return res / 2
	case mid:
		return res/3 + 1
	}
	return 65 * res / 192
}

func natural(tick, prevTick int64, mask, prevMask uint8, first bool, threshold int64) bool {
	return !first && single(mask) && mask != prevMask && tick-prevTick <= threshold
}

// sourceHOPO reports whether each source note plays as HOPO or tap.
func sourceHOPO(src []event, threshold int64) []bool {
	out := make([]bool, len(src))
	for i, e := range src {
		var prev event
		if i > 0 {
			prev = src[i-1]
		}
		h := natural(e.tick, prev.tick, e.mask, prev.mask, i == 0, threshold)
		if e.flip {
			h = !h
		}
		out[i] = e.tap || e.forceHOPO || h && !e.forceStrum
	}
	return out
}

// generate returns every level below the source. Each one selects from the
// previous selection, whether or not the file already has that level.
func generate(tm *timeMap, c *chart, mid bool, o options) map[Level][]genNote {
	source, ok := c.source()
	if !ok {
		return nil
	}
	src := c.levels[source]
	in := analyze(tm, src, c.star)
	threshold := hopoThreshold(tm.res, mid, o)
	wasHOPO := sourceHOPO(src, threshold)

	cands := make([]int, len(src))
	for i := range cands {
		cands[i] = i
	}
	out := map[Level][]genNote{}
	for level := source + 1; level <= Easy; level++ {
		cands = selectEvents(tm, src, in, cands, level)
		var masks []uint8
		if level == Hard {
			masks = hardShapes(src, in, cands)
		} else {
			masks = lowerShapes(src, in, cands, level)
		}
		out[level] = render(tm, src, cands, masks, wasHOPO, level, threshold)
	}
	return out
}

// render trims sustains (4.5) and decides the strum/HOPO flags (4.4).
func render(tm *timeMap, src []event, kept []int, masks []uint8, wasHOPO []bool, level Level, threshold int64) []genNote {
	notes := make([]genNote, len(kept))
	gap := max(1, tm.res/levelLimits[level].sustainDiv)
	for k, i := range kept {
		n := genNote{tick: src[i].tick, length: src[i].length, mask: masks[k]}
		if k+1 < len(kept) {
			n.length = min(n.length, src[kept[k+1]].tick-n.tick-gap)
		}
		if n.length < max(1, tm.res/2) {
			n.length = 0
		}
		var prev genNote
		if k > 0 {
			prev = notes[k-1]
		}
		n.hopo = level == Hard && wasHOPO[i] && single(n.mask) && k > 0 &&
			n.mask != prev.mask && kept[k-1] == i-1
		n.force = n.hopo != natural(n.tick, prev.tick, n.mask, prev.mask, k == 0, threshold)
		notes[k] = n
	}
	return notes
}
