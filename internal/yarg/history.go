package yarg

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	"serverus/internal/scores"
)

// Play is one player's finished game of one chart.
type Play struct {
	RecordID             int64
	Ticks                int64 // the stored local time
	PlayedAt             time.Time
	SHA1                 string // of the chart, upper-case
	Title, Artist        string
	Charter              string
	PlayerID             string
	BandScore, BandStars int
	Run                  scores.Score
	NewBest              bool // of that player, instrument and difficulty, when played
}

// History is what a scores.db holds.
type History struct {
	Plays  []Play // newest first
	bySHA1 map[string][]int
}

type part struct {
	sha1, player, instrument, difficulty string
}

func (p Play) part() part {
	return part{p.SHA1, p.PlayerID, p.Run.Instrument, p.Run.Difficulty}
}

// newHistory takes the plays oldest first.
func newHistory(plays []Play) *History {
	best := map[part]int{}
	for i := range plays {
		before, played := best[plays[i].part()]
		if !played || plays[i].Run.Score > before {
			plays[i].NewBest = true
			best[plays[i].part()] = plays[i].Run.Score
		}
	}
	slices.Reverse(plays)
	h := &History{Plays: plays, bySHA1: map[string][]int{}}
	for i, p := range plays {
		h.bySHA1[p.SHA1] = append(h.bySHA1[p.SHA1], i)
	}
	return h
}

// Has reports whether a chart has been played.
func (h *History) Has(sha1 string) bool { return h != nil && len(h.bySHA1[sha1]) > 0 }

// Best returns the best run of each player, instrument and difficulty of a
// chart, the highest first, and how many games of it were finished.
func (h *History) Best(sha1 string) (runs []scores.Score, games int) {
	if h == nil {
		return nil, 0
	}
	seen := map[int64]bool{}
	best := map[part]scores.Score{}
	for _, i := range h.bySHA1[sha1] {
		p := h.Plays[i]
		seen[p.RecordID] = true
		if run, found := best[p.part()]; !found || p.Run.Score > run.Score {
			best[p.part()] = p.Run
		}
	}
	for _, run := range best {
		runs = append(runs, run)
	}
	slices.SortFunc(runs, func(a, b scores.Score) int {
		return cmp.Or(b.Score-a.Score, cmp.Compare(a.Instrument, b.Instrument),
			cmp.Compare(a.Difficulty, b.Difficulty), cmp.Compare(a.Player, b.Player))
	})
	return runs, len(seen)
}

// matchKey names one game, which every player of it has a row of.
func matchKey(record, ticks int64, checksum []byte) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d|%d|%x", ticks, record, checksum))
	return hex.EncodeToString(sum[:8])
}

// SyncPrefix marks a history row that came from YARG, also after an older node
// that keeps no source_game has relayed it.
const SyncPrefix = "yarg-"

// SyncID names a play the same way every time it is read, so that it enters the
// history once. The player, the record and the time to 100 ns tell plays apart,
// also those of a scores.db started anew.
func (p Play) SyncID() string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d|%d|%s|%d|%s", p.Ticks, p.RecordID, p.PlayerID, p.Run.InstrumentID, p.SHA1))
	return SyncPrefix + hex.EncodeToString(sum[:16])
}
