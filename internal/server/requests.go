package server

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
	"serverus/internal/downloader"
)

type requestView struct {
	ID                  string    `json:"id"`
	GameID              string    `json:"game_id"`
	ProviderID          string    `json:"provider_id"`
	ProviderSongID      string    `json:"provider_song_id"`
	Title               string    `json:"title"`
	Artist              string    `json:"artist"`
	Charter             string    `json:"charter"`
	RequestedBy         int64     `json:"requested_by"` // user ID
	RequestedByUsername string    `json:"requested_by_username"`
	Status              string    `json:"status"`
	ReviewedBy          int64     `json:"reviewed_by,omitempty"` // user ID
	DownloadID          string    `json:"download_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func viewRequest(r db.SongRequest, username string) requestView {
	return requestView{
		ID: r.ID, GameID: r.GameID, ProviderID: r.ProviderID, ProviderSongID: r.ProviderSongID,
		Title: r.Title, Artist: r.Artist, Charter: r.Charter,
		RequestedBy: r.RequestedBy, RequestedByUsername: username, Status: r.Status,
		ReviewedBy: r.ReviewedBy, DownloadID: r.DownloadID, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

// writeRequest sends the stored request with the requester's username.
func (s *server) writeRequest(w http.ResponseWriter, ctx context.Context, status int, id string) {
	req, _, err := s.store.GetSongRequest(ctx, id)
	if err != nil {
		internalError(w, err)
		return
	}
	user, _, err := s.store.GetUserByID(ctx, req.RequestedBy)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, status, viewRequest(req, user.Username))
}

func (s *server) createRequest(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	var body struct {
		ProviderID     string `json:"provider_id"`
		ProviderSongID string `json:"provider_song_id"`
		Title          string `json:"title"`
		Artist         string `json:"artist"`
		Charter        string `json:"charter"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.ProviderSongID) == "" {
		writeError(w, http.StatusBadRequest, "provider_song_id is required")
		return
	}
	provider, ok := s.provider(w, gameID, body.ProviderID)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	id := rand.Text()
	err := s.store.CreateSongRequest(r.Context(), db.SongRequest{
		ID: id, GameID: gameID, ProviderID: provider.ProviderID(), ProviderSongID: body.ProviderSongID,
		Title: body.Title, Artist: body.Artist, Charter: body.Charter, RequestedBy: user.ID,
	})
	if err != nil {
		internalError(w, err)
		return
	}
	s.notify(r.Context(), db.Notification{TargetRole: db.RoleAdmin, Kind: db.KindSongRequest,
		Title: "New song request", Body: user.Username + " requested " + songLabel(body.Title, body.Artist) + ".",
		LinkTab: "admin"})
	s.writeRequest(w, r.Context(), http.StatusCreated, id)
}

func (s *server) listRequests(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	status := r.URL.Query().Get("status")
	switch status {
	case "", db.RequestPending, db.RequestApproved, db.RequestDenied:
	default:
		writeError(w, http.StatusBadRequest, "status must be pending, approved or denied")
		return
	}
	limit, ok := queryLimit(w, r)
	if !ok {
		return
	}
	requests, err := s.store.ListSongRequestsByGame(r.Context(), gameID, status, limit)
	if err != nil {
		internalError(w, err)
		return
	}
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	names := make(map[int64]string, len(users))
	for _, u := range users {
		names[u.ID] = u.Username
	}
	out := make([]requestView, 0, len(requests))
	for _, req := range requests {
		out = append(out, viewRequest(req, names[req.RequestedBy]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "requests": out})
}

// pendingRequest loads {requestId}, writing the error response unless it is a
// pending request of the game. The caller holds reviewMu.
func (s *server) pendingRequest(w http.ResponseWriter, r *http.Request) (db.SongRequest, bool) {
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
	case req.Status != db.RequestPending:
		writeError(w, http.StatusConflict, db.ErrAlreadyReviewed.Error())
	default:
		return req, true
	}
	return db.SongRequest{}, false
}

func (s *server) approveRequest(w http.ResponseWriter, r *http.Request) {
	s.reviewMu.Lock()
	defer s.reviewMu.Unlock()
	req, ok := s.pendingRequest(w, r)
	if !ok {
		return
	}
	if s.worker == nil {
		writeError(w, http.StatusServiceUnavailable, "downloads unavailable")
		return
	}
	if _, ok := s.provider(w, req.GameID, req.ProviderID); !ok {
		return
	}
	// A disconnecting client must not leave a queued download on a pending request.
	ctx := context.WithoutCancel(r.Context())
	download, err := s.worker.Enqueue(ctx, db.Download{
		GameID: req.GameID, ProviderID: req.ProviderID, ProviderSongID: req.ProviderSongID,
		Title: req.Title, Artist: req.Artist, Charter: req.Charter,
	})
	switch {
	case errors.Is(err, downloader.ErrAlreadyQueued):
		writeError(w, http.StatusConflict, err.Error()) // stays pending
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
	if req, ok := s.pendingRequest(w, r); ok {
		s.finishReview(w, r.Context(), req.ID, db.RequestDenied, "")
	}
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
