package downcharter

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

const frets = "GRYBO"

func maskOf(s string) (m uint8) {
	for _, c := range s {
		if c == 'P' {
			return openNote
		}
		m |= 1 << strings.IndexRune(frets, c)
	}
	return m
}

func nameOf(m uint8) (s string) {
	for i, c := range frets {
		if m&(1<<i) != 0 {
			s += string(c)
		}
	}
	return s
}

func TestReduceHard(t *testing.T) {
	for in, want := range map[string]string{
		"G": "G", "GR": "GR", "GO": "GB", "GRY": "GY", "RYB": "RB",
		"YBO": "YO", "GYO": "GY", "GBO": "BO", "GRYBO": "RB",
	} {
		if got := nameOf(reduceHard(maskOf(in))); got != want {
			t.Errorf("reduceHard(%s) = %s, want %s", in, got, want)
		}
	}
}

func items(source string) (out []item) {
	for _, c := range source {
		m := maskOf(string(c))
		out = append(out, item{p: sourcePosition(m), src: m})
	}
	return out
}

func TestRemapGoldens(t *testing.T) {
	for _, c := range [][3]string{
		{"GGRRYY", "GGRRYY", "GGRRYY"},
		{"BBYYRR", "YYRRGG", "YYRRGG"},
		{"GRYRG", "GRYRG", "GRYRG"},
		{"GOGOGO", "GBGBGB", "GYGYGY"},
		{"YBOBY", "RYBYR", "GRYRG"},
		{"PGPGPG", "GRGRGR", "GRGRGR"},
		{"OOOO", "BBBB", "YYYY"},
	} {
		for i, lanes := range []int{4, 3} {
			got := ""
			for _, m := range remap(items(c[0]), lanes) {
				got += nameOf(m)
			}
			if got != c[i+1] {
				t.Errorf("%s with %d lanes = %s, want %s", c[0], lanes, got, c[i+1])
			}
		}
	}
}

func pathCost(it []item, roots []int, lanes int) int {
	total := anchorCost(it[0], roots[0], lanes)
	for i := 1; i < len(it); i++ {
		total += transitionCost(it[i-1], it[i], roots[i-1], roots[i], lanes)
	}
	return total
}

func TestRemapMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		lanes := 3 + rng.IntN(2)
		it := make([]item, 1+rng.IntN(6))
		for i := range it {
			m := uint8(1 + rng.IntN(31))
			it[i] = item{p: sourcePosition(m), src: m, width: rng.IntN(3)}
		}
		best := math.MaxInt
		var walk func(roots []int)
		walk = func(roots []int) {
			if len(roots) == len(it) {
				best = min(best, pathCost(it, roots, lanes))
				return
			}
			for _, r := range states(it[len(roots)], lanes) {
				walk(append(slices.Clone(roots), r))
			}
		}
		walk(nil)
		var roots []int
		for i, m := range remap(it, lanes) {
			lo, _ := lowHigh(m)
			if m&fretBits == 0 {
				t.Fatalf("item %d lost its frets", i)
			}
			roots = append(roots, lo)
		}
		if got := pathCost(it, roots, lanes); got != best {
			t.Fatalf("DP cost %d, brute force %d", got, best)
		}
	}
}

// stream is a G R Y B run of equal subdivisions.
func stream(measures, perBeat int) []event {
	var out []event
	for i := range measures * 4 * perBeat {
		out = append(out, event{tick: int64(i * 192 / perBeat), mask: 1 << (i % 4)})
	}
	return out
}

func mustMap(t testing.TB, mbpm int64) *timeMap {
	tm, err := newTimeMap(192, []tempo{{num: 60_000_000_000, den: mbpm}}, nil, tempo{num: 500_000, den: 1})
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

// TestDensity reproduces the table of spec 3.5.
func TestDensity(t *testing.T) {
	for _, c := range []struct {
		bpm     int64
		perBeat int
		want    [3]float64 // H, M, E notes per second
	}{
		{60, 4, [3]float64{4, 2, 1.5}},
		{120, 4, [3]float64{4, 2, 2}},
		{200, 4, [3]float64{5, 3.33, 1.67}},
		{120, 2, [3]float64{4, 2, 2}},
		{160, 2, [3]float64{5.33, 2.67, 1.33}},
	} {
		const measures = 40
		tm := mustMap(t, c.bpm*1000)
		src := stream(measures, c.perBeat)
		out := generate(tm, &chart{levels: [4][]event{Expert: src}}, false, options{cutoff: -1})
		seconds := float64(tm.us(measures*4*192)) / 1e6
		for i, level := range []Level{Hard, Medium, Easy} {
			if got := float64(len(out[level])) / seconds; math.Abs(got-c.want[i]) > 0.1 {
				t.Errorf("%d bpm, %d per beat, %s: %.2f nps, want %.2f", c.bpm, c.perBeat, level, got, c.want[i])
			}
		}
	}
}

func TestTrillGuard(t *testing.T) {
	var src []event
	for i := range 64 {
		src = append(src, event{tick: int64(i * 48), mask: 1 << (i % 2)})
	}
	tm := mustMap(t, 120_000) // 125 ms steps
	out := generate(tm, &chart{levels: [4][]event{Expert: src}}, false, options{cutoff: -1})
	for i := 1; i < len(out[Hard]); i++ {
		if gap := tm.us(out[Hard][i].tick) - tm.us(out[Hard][i-1].tick); gap < 300_000 {
			t.Fatalf("trill gap %d us", gap)
		}
	}
}

func TestShapesAndFlags(t *testing.T) {
	// Slow GO chords stay; a lone open stays on Hard and Medium, not on Easy.
	src := []event{
		{tick: 0, mask: fretG | fretO, length: 700},
		{tick: 768, mask: openNote},
		{tick: 1536, mask: maskOf("R") | openNote},
	}
	out := generate(mustMap(t, 120_000), &chart{levels: [4][]event{Expert: src}}, false, options{cutoff: -1})
	for level, want := range map[Level][]uint8{
		Hard:   {maskOf("GB"), openNote, maskOf("R")},
		Medium: {0, openNote, 0},
	} {
		for i, m := range want {
			if m != 0 && out[level][i].mask != m {
				t.Errorf("%s note %d = %b, want %b", level, i, out[level][i].mask, m)
			}
		}
	}
	for _, n := range out[Easy] {
		if !single(n.mask) || n.mask&fretBits == 0 {
			t.Errorf("Easy note %b", n.mask)
		}
	}
	if got := out[Hard][0].length; got != 700 {
		t.Errorf("sustain = %d", got)
	}

	// A natural HOPO stays one on Hard and is forced off nowhere.
	hopo := []event{{tick: 0, mask: fretG}, {tick: 60, mask: maskOf("R")}}
	n := generate(mustMap(t, 60_000), &chart{levels: [4][]event{Expert: hopo}}, false, options{cutoff: -1})[Hard]
	if len(n) != 2 || !n[1].hopo || n[1].force {
		t.Errorf("hard = %+v", n)
	}
}
