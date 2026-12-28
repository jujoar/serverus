package downcharter

// item is one retained event to be remapped onto fewer lanes.
type item struct {
	p      int   // source position in half-frets, -2 for open
	width  int   // target chord width, 0 for a single note
	kept   bool  // open note that stays open
	src    uint8 // source mask
	phrase int
}

func sourcePosition(mask uint8) int {
	if mask&fretBits == 0 {
		return -2
	}
	lo, hi := lowHigh(mask)
	return lo + hi
}

// states lists the candidate roots; -1 stands for a kept open note.
func states(it item, lanes int) []int {
	if it.kept {
		return []int{-1}
	}
	s := make([]int, lanes-it.width)
	for r := range s {
		s[r] = r
	}
	return s
}

func position2(it item, root int) int {
	if root < 0 {
		return -2
	}
	return 2*root + it.width
}

func targetMask(it item, root int) uint8 {
	if root < 0 {
		return openNote
	}
	return 1<<root | 1<<(root+it.width)
}

func sign(x int) int { return min(max(x, -1), 1) }

var jumpCost = [...]int{0, 0, 0, 2, 4, 7, 10}

func anchorCost(it item, root, lanes int) int {
	if root < 0 {
		return 0
	}
	d := 4*position2(it, root) - max(it.p, 0)*(lanes-1)
	if it.p == 0 || it.p == 8 {
		d *= 2
	}
	return max(d, -d)
}

func transitionCost(prev, cur item, prevRoot, root, lanes int) int {
	q, pq := position2(cur, root), position2(prev, prevRoot)
	cost := anchorCost(cur, root, lanes)
	s, u := sign(cur.p-prev.p), sign(q-pq)
	switch {
	case s == u:
	case s == 0 || u == 0:
		cost += 24
	default:
		cost += 64
	}
	if root >= 0 && prevRoot >= 0 {
		cost += jumpCost[max(q-pq, pq-q)]
	}
	if cur.src == prev.src && (cur.width > 0) == (prev.width > 0) &&
		targetMask(cur, root) != targetMask(prev, prevRoot) {
		cost += 10000
	}
	return cost
}

// remap returns the target mask of every item, solving each phrase alone.
func remap(items []item, lanes int) []uint8 {
	out := make([]uint8, len(items))
	for start := 0; start < len(items); {
		end := start + 1
		for end < len(items) && items[end].phrase == items[start].phrase {
			end++
		}
		solve(items[start:end], lanes, out[start:end])
		start = end
	}
	return out
}

// solve runs the DP backwards and then walks forwards, so that ties take the
// lowest fret from the first event on.
func solve(items []item, lanes int, out []uint8) {
	rest := make([][]int, len(items)) // cheapest cost after each state
	next := make([][]int, len(items)) // chosen state index of the following event
	for i := len(items) - 1; i >= 0; i-- {
		roots := states(items[i], lanes)
		rest[i], next[i] = make([]int, len(roots)), make([]int, len(roots))
		if i == len(items)-1 {
			continue
		}
		for a, r := range roots {
			best := -1
			for b, nr := range states(items[i+1], lanes) {
				c := transitionCost(items[i], items[i+1], r, nr, lanes) + rest[i+1][b]
				if best < 0 || c < best {
					best, next[i][a] = c, b
				}
			}
			rest[i][a] = best
		}
	}
	at, best := 0, -1
	for a, r := range states(items[0], lanes) {
		if c := anchorCost(items[0], r, lanes) + rest[0][a]; best < 0 || c < best {
			at, best = a, c
		}
	}
	for i := range items {
		out[i] = targetMask(items[i], states(items[i], lanes)[at])
		at = next[i][at]
	}
}
