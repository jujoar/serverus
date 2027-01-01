package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

const (
	maxBatch     = 200
	maxBatchBody = 256 << 10
)

// What became of one item of a batch, and why it was not queued.
const (
	batchQueued  = "queued"
	batchSkipped = "skipped"
	batchFailed  = "failed"

	reasonDuplicate = "duplicate"      // twice in this batch
	reasonQueued    = "already_queued" // waiting or running
	reasonOwned     = "in_library"     // this very chart was downloaded and is still here
	reasonInvalid   = "invalid"
	reasonProvider  = "unknown_provider"
	reasonError     = "error"
	reasonDisabled  = "provider_disabled"
	reasonManual    = "manual"    // only a person can download it
	reasonStale     = "stale"     // search again
)

type batchItem struct {
	ProviderID     string `json:"provider_id"`
	ProviderSongID string `json:"provider_song_id"`
	Title          string `json:"title"`
	Artist         string `json:"artist"`
	Charter        string `json:"charter"`
}

type batchResult struct {
	ProviderID     string        `json:"provider_id"`
	ProviderSongID string        `json:"provider_song_id"`
	Status         string        `json:"status"`
	Reason         string        `json:"reason,omitempty"`
	Download       *downloadView `json:"download,omitempty"`
}

// enqueueBatch queues several search results at once. Each is judged on its own:
// one that cannot be queued does not stop the others.
func (s *server) enqueueBatch(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	if s.worker == nil || s.registry == nil {
		writeError(w, http.StatusServiceUnavailable, "downloads unavailable")
		return
	}
	var req struct {
		Items     []batchItem `json:"items"`
		Downchart bool        `json:"downchart"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBatchBody)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(req.Items) == 0 || len(req.Items) > maxBatch {
		writeError(w, http.StatusBadRequest, "items must hold 1 to 200 songs")
		return
	}
	if req.Downchart && s.readOnly() {
		writeError(w, http.StatusForbidden, readOnlyDownchart)
		return
	}
	if err := checkSpace(s.cfg.Server.SongsDirs[gameID], 0); diskspace.IsDiskFull(err) {
		s.logger.Error("batch rejected", "game_id", gameID, "err", err)
		writeError(w, http.StatusInsufficientStorage, err.Error())
		return
	} else if err != nil {
		s.logger.Warn("disk space check failed", "game_id", gameID, "err", err)
	}

	results := make([]batchResult, len(req.Items))
	owned := map[string]map[string]bool{} // by provider: the song IDs in the library
	seen := map[[2]string]bool{}
	var jobs []db.Download
	var of []int // of[n] is the item of jobs[n]
	for i, item := range req.Items {
		var p providers.SongProvider
		var found bool
		if item.ProviderID == "" {
			if list := s.registry.List(gameID); len(list) > 0 {
				p, found = list[0], true
			}
		} else {
			p, found = s.registry.Get(gameID, item.ProviderID)
		}
		out := &results[i]
		out.ProviderID, out.ProviderSongID, out.Status = item.ProviderID, item.ProviderSongID, batchFailed
		if strings.TrimSpace(item.ProviderSongID) == "" {
			out.Reason = reasonInvalid
			continue
		}
		if !found {
			out.Reason = reasonProvider
			continue
		}
		out.ProviderID = p.ProviderID()
		if !s.enabled(p) {
			out.Reason = reasonDisabled
			continue
		}
		if checker, ok := p.(providers.Checker); ok {
			if err := checker.Check(item.ProviderSongID); errors.Is(err, providers.ErrManualDownload) {
				out.Status, out.Reason = batchSkipped, reasonManual
				continue
			} else if err != nil {
				out.Reason = reasonStale
				continue
			}
		}
		if key := [2]string{out.ProviderID, item.ProviderSongID}; seen[key] {
			out.Status, out.Reason = batchSkipped, reasonDuplicate
			continue
		} else {
			seen[key] = true
		}
		if owned[out.ProviderID] == nil {
			ids, err := s.ownedCharts(r, gameID, out.ProviderID, req.Items)
			if err != nil {
				internalError(w, err)
				return
			}
			owned[out.ProviderID] = ids
		}
		if owned[out.ProviderID][item.ProviderSongID] {
			out.Status, out.Reason = batchSkipped, reasonOwned
			continue
		}
		jobs, of = append(jobs, db.Download{
			GameID: gameID, ProviderID: out.ProviderID, ProviderSongID: item.ProviderSongID,
			Title: item.Title, Artist: item.Artist, Charter: item.Charter, Downchart: req.Downchart,
			Meta: s.seen.get(out.ProviderID, item.ProviderSongID),
		}), append(of, i)
	}

	added, errs := s.worker.EnqueueAll(r.Context(), jobs)
	view, _, err := s.downloadViewer(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	for n, i := range of {
		out := &results[i]
		switch {
		case errors.Is(errs[n], downloader.ErrAlreadyQueued):
			out.Status, out.Reason = batchSkipped, reasonQueued
		case errs[n] != nil:
			s.logger.Error("queue batch item", "game_id", gameID, "err", errs[n])
			out.Reason = reasonError
		default:
			v := view(added[n])
			out.Status, out.Download = batchQueued, &v
		}
	}
	counts := map[string]int{}
	for _, res := range results {
		counts[res.Status]++
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"results": results, batchQueued: counts[batchQueued], batchSkipped: counts[batchSkipped], batchFailed: counts[batchFailed],
	})
}

// ownedCharts returns which charts of one provider the library already has.
func (s *server) ownedCharts(r *http.Request, gameID, providerID string, items []batchItem) (map[string]bool, error) {
	asResults := make([]providers.SearchResult, len(items))
	for i, item := range items {
		asResults[i] = providers.SearchResult{ProviderID: providerID, ProviderSongID: item.ProviderSongID, Title: item.Title, Artist: item.Artist}
	}
	marked, err := s.markOwned(r.Context(), gameID, asResults)
	if err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, m := range marked {
		if m.Owned == ownedExact {
			ids[m.ProviderSongID] = true
		}
	}
	return ids, nil
}
