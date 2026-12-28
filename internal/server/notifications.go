package server

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
)

type notificationView struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	LinkTab   string    `json:"link_tab"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
	RefID     string    `json:"ref_id,omitempty"`
	// ActionStatus is the referred request's status now, for admins.
	ActionStatus string `json:"action_status"`
}

// notify raises an alert, best-effort: the action that caused it has happened.
func (s *server) notify(ctx context.Context, n db.Notification) {
	if err := s.store.CreateNotification(context.WithoutCancel(ctx), n); err != nil {
		s.logger.Warn("notification failed", "kind", n.Kind, "err", err)
	}
}

func (s *server) listNotifications(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	limit, ok := queryLimit(w, r)
	if !ok {
		return
	}
	list, err := s.store.ListNotifications(r.Context(), user.Role, user.SyncID, limit)
	var unread int
	if err == nil {
		unread, err = s.store.CountUnreadNotifications(r.Context(), user.Role, user.SyncID)
	}
	if err != nil {
		internalError(w, err)
		return
	}
	tabs, err := s.pendingTabs(r.Context(), user.Role)
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]notificationView, 0, len(list))
	for _, n := range list {
		out = append(out, notificationView{ID: n.ID, Kind: n.Kind, Title: n.Title, Body: n.Body,
			LinkTab: n.LinkTab, Read: !n.ReadAt.IsZero(), CreatedAt: n.CreatedAt,
			RefID: n.RefID, ActionStatus: n.ActionStatus})
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifications": out, "unread_count": unread, "pending_tabs": tabs})
}

// pendingTabs counts what waits for an admin's decision, per UI tab.
type pendingTabs struct {
	Network     int `json:"network"`
	Admin       int `json:"admin"`
	AdminSongs  int `json:"admin_songs"`
	AdminAccess int `json:"admin_access"`
}

func (s *server) pendingTabs(ctx context.Context, role string) (pendingTabs, error) {
	if role != db.RoleAdmin {
		return pendingTabs{}, nil
	}
	batches, err := s.store.PendingBulkDeletes(ctx)
	if err != nil {
		return pendingTabs{}, err
	}
	accounts, err := s.store.CountPendingAccountRequests(ctx)
	if err != nil {
		return pendingTabs{}, err
	}
	songs, err := s.store.CountPendingSongRequests(ctx)
	return pendingTabs{Network: len(batches) + len(s.joins.pending()), Admin: accounts + songs,
		AdminSongs: songs, AdminAccess: accounts}, err
}

func (s *server) readNotification(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid notification id")
		return
	}
	err = s.store.MarkNotificationRead(r.Context(), id, user.Role, user.SyncID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, "notification not found")
	case err != nil:
		internalError(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (s *server) readAllNotifications(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	if err := s.store.MarkAllNotificationsRead(r.Context(), user.Role, user.SyncID); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// songLabel names a requested song, whose details the client may have left out.
func songLabel(title, artist string) string {
	switch {
	case title == "":
		return "a song"
	case artist == "":
		return title
	}
	return artist + " - " + title
}

// notifyReview tells the requester the outcome.
func (s *server) notifyReview(ctx context.Context, id, status string) {
	req, found, err := s.store.GetSongRequest(ctx, id)
	var user db.User
	if err == nil && found {
		user, found, err = s.store.GetUserByID(ctx, req.RequestedBy)
	}
	if err != nil || !found || user.SyncID == "" {
		if err != nil {
			s.logger.Warn("notification failed", "kind", db.KindSongRequestUpdate, "err", err)
		}
		return
	}
	tab := "library"
	if status == db.RequestApproved {
		tab = "downloads"
	}
	s.notify(ctx, db.Notification{TargetUserSyncID: user.SyncID, Kind: db.KindSongRequestUpdate,
		Title: "Song request " + status, Body: songLabel(req.Title, req.Artist) + " was " + status + ".",
		LinkTab: tab})
}

