// Package scorewatch notices what has been played in Clone Hero by comparing its
// scoredata.bin, which keeps no dates, with what the file held before. It only
// reads the file.
package scorewatch

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
)

// Tracker keeps the history of one node. It is safe for concurrent use.
type Tracker struct {
	store  *db.DB
	reader scores.Reader
	after  atomic.Pointer[func(context.Context)]

	mu      sync.Mutex
	path    string // of the last file compared, with its size and time
	size    int64
	modTime time.Time
}

// New returns a Tracker that keeps its history in store.
func New(store *db.DB) *Tracker { return &Tracker{store: store} }

// AfterCheck sets what Watch runs after each look at the file, in place of any
// set before.
func (t *Tracker) AfterCheck(fn func(context.Context)) { t.after.Store(&fn) }

// Read returns the records of the file at path; see scores.Reader.
func (t *Tracker) Read(path string) (scores.File, scores.Status) { return t.reader.Read(path) }

// Check records what has been played since the file was last compared. The file
// is opened only if its size or time has changed.
func (t *Tracker) Check(ctx context.Context, path string) (scores.Status, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	info, statErr := os.Stat(path)
	file, status := t.reader.Read(path)
	if status != scores.StatusOK || statErr != nil {
		return status, nil
	}
	if path == t.path && info.Size() == t.size && info.ModTime().Equal(t.modTime) {
		return status, nil
	}
	if err := t.compare(ctx, path, file, info.ModTime()); err != nil {
		return status, err
	}
	t.path, t.size, t.modTime = path, info.Size(), info.ModTime()
	return status, nil
}

// compare stores what changed in file. The first look at a file only takes note
// of it: everything in it was played before, at unknown times.
func (t *Tracker) compare(ctx context.Context, path string, file scores.File, saved time.Time) error {
	last, seen, err := t.store.ScoreSnapshot(ctx)
	if err != nil {
		return err
	}
	baseline := last != path
	// The game saves when a song ends, so the file's time is when it was played,
	// also after Serverus was not running.
	at := saved
	if now := time.Now(); at.After(now) {
		at = now
	}
	var changed []db.ScoreChart
	var played []db.RecentPlay
	for md5, song := range file {
		old, known := seen[md5]
		encoded, err := json.Marshal(song.Scores)
		if err != nil {
			return err
		}
		chart := db.ScoreChart{MD5: md5, Plays: song.Plays, Scores: string(encoded)}
		if !baseline && known && old == chart {
			continue
		}
		changed = append(changed, chart)
		if baseline {
			continue
		}
		var before []scores.Score
		if known {
			// A damaged row only makes every run look new.
			_ = json.Unmarshal([]byte(old.Scores), &before)
		}
		best := improved(before, song.Scores)
		if known && song.Plays <= old.Plays && best == nil {
			continue
		}
		play := db.RecentPlay{MD5: md5, PlayedAt: at.UnixMilli(), Plays: song.Plays}
		if best != nil {
			run, err := json.Marshal(best)
			if err != nil {
				return err
			}
			play.Score = string(run)
		}
		played = append(played, play)
	}
	if !baseline && len(changed) == 0 {
		return nil
	}
	return t.store.SaveScoreSnapshot(ctx, path, baseline, changed, played)
}

// improved returns the highest of the runs in now that are new or better than
// before, or nil.
func improved(before, now []scores.Score) *scores.Score {
	var best *scores.Score
	for i, run := range now {
		j := slices.IndexFunc(before, func(b scores.Score) bool {
			return b.InstrumentID == run.InstrumentID && b.Difficulty == run.Difficulty
		})
		if j >= 0 {
			b := before[j]
			if run.Score <= b.Score && run.Stars <= b.Stars && run.Percent <= b.Percent && (b.FullCombo || !run.FullCombo) {
				continue
			}
		}
		if best == nil || run.Score > best.Score {
			best = &now[i]
		}
	}
	return best
}

// Watch checks the file that path names at once and then every interval, until
// ctx is canceled.
func (t *Tracker) Watch(ctx context.Context, every time.Duration, path func() string) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if _, err := t.Check(ctx, path()); err != nil && ctx.Err() == nil {
			slog.Warn("track played songs", "err", err)
		}
		if after := t.after.Load(); after != nil {
			(*after)(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
