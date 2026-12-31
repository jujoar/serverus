package server

import (
	"context"
	"crypto/rand"
	"net/http"
	"strings"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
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
	if !ok || !downloadable(w, provider, body.ProviderSongID) {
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
		LinkTab: "admin:songs", RefID: id})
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
