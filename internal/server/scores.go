package server

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"serverus/internal/db"
	"serverus/internal/scores"
)

// The one game whose score file is read.
const scoreGame = "clone-hero"

// The most songs one summary request may name: the largest page of the library.
var maxSummaries = pageSizes[len(pageSizes)-1]

// scorePath is where this node looks for Clone Hero's scores. No request can name
// another file.
func (s *server) scorePath() string {
	return cmp.Or(s.cfg.Live().ScoreDataPath, s.scoreDefault())
}

func (s *server) readScores(gameID string) (scores.File, scores.Status) {
	if gameID != scoreGame {
		return nil, scores.StatusMissing
	}
	return s.tracker.Read(s.scorePath())
}

type songRecord struct {
	Plays  int            `json:"plays"`
	Scores []scores.Score `json:"scores"` // the highest first
}

func (s *server) record(ctx context.Context, root string, song db.Song, file scores.File) (songRecord, error) {
	out := songRecord{Scores: []scores.Score{}}
	hashes, err := s.chartHashes(ctx, root, song)
	if err != nil {
		return out, err
	}
	for _, hash := range hashes.MD5s {
		out.Plays += file[hash].Plays
		out.Scores = append(out.Scores, file[hash].Scores...)
	}
	slices.SortStableFunc(out.Scores, func(a, b scores.Score) int { return b.Score - a.Score })
	return out, nil
}

// songScores lists what Clone Hero on this computer has recorded for a song.
// status says why there may be nothing.
func (s *server) songScores(w http.ResponseWriter, r *http.Request) {
	gameID, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("songId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, "song not found")
		return
	}
	file, status := s.readScores(gameID)
	found := songRecord{Scores: []scores.Score{}}
	if len(file) > 0 {
		if found, err = s.record(r.Context(), root, songs[i], file); err != nil {
			internalError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status, "plays": found.Plays, "scores": found.Scores})
}

type scoreSummary struct {
	Count     int  `json:"count"`
	FullCombo bool `json:"full_combo"`
}

// scoreSummaries says which of the songs in ids have recorded scores, for one
// page of the library.
func (s *server) scoreSummaries(w http.ResponseWriter, r *http.Request) {
	gameID, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	ids := strings.Split(r.URL.Query().Get("ids"), ",")
	wanted := map[int64]bool{}
	for _, text := range ids {
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil || len(ids) > maxSummaries {
			writeError(w, http.StatusBadRequest, "ids must name 1 to 25 songs")
			return
		}
		wanted[id] = true
	}
	file, status := s.readScores(gameID)
	found := map[string]scoreSummary{}
	for _, song := range songs {
		if len(file) == 0 || !wanted[song.ID] {
			continue
		}
		record, err := s.record(r.Context(), root, song, file)
		if err != nil {
			internalError(w, err)
			return
		}
		if len(record.Scores) > 0 {
			found[strconv.FormatInt(song.ID, 10)] = scoreSummary{
				Count:     len(record.Scores),
				FullCombo: slices.ContainsFunc(record.Scores, func(x scores.Score) bool { return x.FullCombo }),
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status, "songs": found})
}
