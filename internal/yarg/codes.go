package yarg

import (
	"math"

	"serverus/internal/scores"
)

// Instruments by YARG's code. The names are those of the web UI's instrument
// keys. A code not listed is reported as "other".
var instruments = map[int64]string{
	0: "guitar", 1: "bass", 2: "rhythm", 3: "guitarcoop", 4: "keys",
	10: "guitarghl", 11: "bassghl", 12: "rhythmghl", 13: "guitarcoopghl", 14: "guitarghl",
	20: "drumsFour", 21: "drumsPro", 22: "drumsFive", 23: "drums",
	30: "guitarPro", 31: "guitarPro", 32: "bassPro", 33: "bassPro", 34: "keysPro",
	40: "vocals", 41: "harmony", 42: "vocals", // 42 is the nightly builds'
}

var difficulties = []string{"beginner", "easy", "medium", "hard", "expert", "expert_plus"}

// Star amounts past five: five stars of a special kind.
var starTiers = map[int64]string{6: "gold", 7: "silver", 8: "brutal"}

// run turns a stored result into the shape scores of both games share. Its
// stars stay within Clone Hero's range, with the special kinds beside them.
func (r row) run() scores.Score {
	out := scores.Score{
		SourceGame: scores.YARG, Instrument: "other", InstrumentID: int(r.instrument), Score: int(r.score),
		FullCombo: r.fc, Speed: speed(r.speed), Stars: int(max(min(r.stars, 5), 0)), StarTier: starTiers[r.stars],
		Percent: r.accuracy(), Player: r.player,
		NotesHit: count(r.hit), NotesMissed: count(r.missed),
		BandScore: count(r.bandScore), BandStars: int(max(min(r.bandStars, 5), 0)), BandStarTier: starTiers[r.bandStars],
	}
	if name, ok := instruments[r.instrument]; ok {
		out.Instrument = name
	}
	if r.difficulty >= 0 && r.difficulty < int64(len(difficulties)) {
		out.Difficulty = difficulties[r.difficulty]
	}
	return out
}

// count keeps a stored number within what a chart or a score can reach.
func count(n int64) int { return int(max(min(n, math.MaxInt32), 0)) }

// accuracy is the share of notes hit, 0 to 100, rounded down so that only a run
// with none missed reads 100. YARG stores a fraction; older rows have none.
func (r row) accuracy() int {
	share := r.percent.Float64
	switch {
	case !r.percent.Valid && r.hit+r.missed > 0:
		share = float64(r.hit) / float64(r.hit+r.missed)
	case share > 1:
		share /= 100
	}
	return int(max(min(share, 1), 0)*100 + 1e-4)
}

// speed turns YARG's multiplier into a percentage.
func speed(multiplier float64) int {
	if multiplier <= 0 || math.IsNaN(multiplier) || multiplier > 100 {
		return 100
	}
	return int(math.Round(multiplier * 100))
}
