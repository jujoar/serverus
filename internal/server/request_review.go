package server

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"serverus/internal/auth"
	"serverus/internal/db"
	"serverus/internal/downloader"
)

// reviewableRequest loads {requestId}, writing the error response unless it is a
// request of the game in one of the statuses. The caller holds reviewMu.
func (s *server) reviewableRequest(w http.ResponseWriter, r *http.Request, statuses ...string) (db.SongRequest, bool) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return db.SongRequest{}, false
	}
	req, found, err := s.store.GetSongRequest(r.Context(), r.PathValue("requestId"))
	switch {
	case err != nil:
		internalError(w, err)
	case !found || req.GameID != gameID:
		writeError(w, http.StatusNotFound, "request not found")
	case !slices.Contains(statuses, req.Status):
		writeError(w, http.StatusConflict, db.ErrAlreadyReviewed.Error())
	default:
		return req, true
	}
	return db.SongRequest{}, false
}

func (s *server) approveRequest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Downchart bool `json:"downchart"`
	}
	if !readOptionalJSON(w, r, &body) {
		return
	}
	s.reviewMu.Lock()
	defer s.reviewMu.Unlock()
	req, ok := s.reviewableRequest(w, r, db.RequestPending, db.RequestDenied)
	if !ok {
		return
	}
	if s.worker == nil {
		writeError(w, http.StatusServiceUnavailable, "downloads unavailable")
		return
	}
	if body.Downchart && s.readOnly() {
		writeError(w, http.StatusForbidden, readOnlyDownchart)
		return
	}
	p, ok := s.provider(w, req.GameID, req.ProviderID)
	if !ok || !downloadable(w, p, req.ProviderSongID) {
		return
	}
	// A disconnecting client must not leave a queued download on an unapproved request.
	ctx := context.WithoutCancel(r.Context())
	download, err := s.worker.Enqueue(ctx, db.Download{
		GameID: req.GameID, ProviderID: req.ProviderID, ProviderSongID: req.ProviderSongID,
		Title: req.Title, Artist: req.Artist, Charter: req.Charter, Downchart: body.Downchart,
		Meta: s.seen.get(req.ProviderID, req.ProviderSongID),
	})
	switch {
	case errors.Is(err, downloader.ErrAlreadyQueued):
		writeError(w, http.StatusConflict, err.Error()) // status unchanged
		return
	case err != nil:
		internalError(w, err)
		return
	}
	s.finishReview(w, ctx, req.ID, db.RequestApproved, download.ID)
}

func (s *server) denyRequest(w http.ResponseWriter, r *http.Request) {
	s.reviewMu.Lock()
	defer s.reviewMu.Unlock()
	if req, ok := s.reviewableRequest(w, r, db.RequestPending); ok {
		s.finishReview(w, r.Context(), req.ID, db.RequestDenied, "")
	}
}

// revokeRequest reverts an approval to denied. A download still in progress is
// cancelled; a song already downloaded stays in the library.
func (s *server) revokeRequest(w http.ResponseWriter, r *http.Request) {
	s.reviewMu.Lock()
	defer s.reviewMu.Unlock()
	req, ok := s.reviewableRequest(w, r, db.RequestApproved)
	if !ok {
		return
	}
	ctx := context.WithoutCancel(r.Context())
	if s.worker != nil && req.DownloadID != "" {
		// One that is already finishing completes: the song stays in the library.
		if _, err := s.worker.Cancel(ctx, req.DownloadID); err != nil && !errors.Is(err, downloader.ErrFinishing) {
			internalError(w, err)
			return
		}
	}
	reviewer, _ := auth.UserFromContext(ctx)
	if err := s.store.RevokeSongRequest(ctx, req.ID, reviewer.ID); err != nil {
		internalError(w, err)
		return
	}
	s.notifyReview(ctx, req.ID, db.RequestDenied)
	s.writeRequest(w, ctx, http.StatusOK, req.ID)
}

func (s *server) finishReview(w http.ResponseWriter, ctx context.Context, id, status, downloadID string) {
	reviewer, _ := auth.UserFromContext(ctx)
	if err := s.store.ReviewSongRequest(ctx, id, status, reviewer.ID, downloadID); err != nil {
		internalError(w, err)
		return
	}
	s.notifyReview(context.WithoutCancel(ctx), id, status)
	s.writeRequest(w, ctx, http.StatusOK, id)
}
