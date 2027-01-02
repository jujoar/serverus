package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
	"serverus/internal/downloader"
)

const statusCancelled = "cancelled"

// downloadView is a queue entry as the API sends it. The byte counts, speed and
// finishing are live values of the running job, and zero otherwise.
type downloadView struct {
	ID              string    `json:"id"`
	GameID          string    `json:"game_id"`
	ProviderID      string    `json:"provider_id"`
	ProviderSongID  string    `json:"provider_song_id"`
	Title           string    `json:"title"`
	Artist          string    `json:"artist"`
	Charter         string    `json:"charter"`
	Status          string    `json:"status"` // a db status, or "cancelled"
	Progress        int       `json:"progress"`
	ErrorMessage    string    `json:"error_message"`
	Downchart       bool      `json:"downchart"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	BytesDownloaded int64     `json:"bytes_downloaded"`
	TotalBytes      int64     `json:"total_bytes"` // 0 if unknown
	SpeedBPS        int64     `json:"speed_bps"`
	Finishing       bool      `json:"finishing"`  // downloaded, being indexed
	CanCancel       bool      `json:"can_cancel"` // by the signed-in user

	// Set by the queue's listing only. Song is the library song a completed
	// download became; Chart is what its search told, known or not.
	Song  *manifestSong  `json:"song,omitempty"`
	Chart *downloadChart `json:"chart,omitempty"`
	// Gone: the song it became is no longer in the library. Unknown, and so
	// false, for downloads from before their landing place was recorded.
	Gone bool `json:"gone,omitempty"`
	// Catalog is set for a download of the visuals catalog, which has no chart.
	Catalog *catalogDownload `json:"catalog,omitempty"`
}

type catalogDownload struct {
	Target string `json:"target"`
	catalogResult
}

// downloadViewer renders downloads for the signed-in user, and tells which they
// may cancel: admins any, users those queued for their own requests.
func (s *server) downloadViewer(ctx context.Context) (view func(db.Download) downloadView, mayCancel func(id string) bool, err error) {
	user, _ := auth.UserFromContext(ctx)
	var own map[string]bool
	if user.Role != db.RoleAdmin {
		if own, err = s.store.RequestedDownloadIDs(ctx, user.ID); err != nil {
			return nil, nil, err
		}
	}
	mayCancel = func(id string) bool { return user.Role == db.RoleAdmin || own[id] }
	view = func(d db.Download) downloadView {
		v := downloadView{
			ID: d.ID, GameID: d.GameID, ProviderID: d.ProviderID, ProviderSongID: d.ProviderSongID,
			Title: d.Title, Artist: d.Artist, Charter: d.Charter, Status: d.Status, Progress: d.Progress,
			ErrorMessage: d.ErrorMessage, Downchart: d.Downchart, Note: d.Note,
			CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
		}
		plain(&v.Title, &v.Artist, &v.Charter)
		if d.ProviderID == catalogProvider {
			var job catalogJob
			entry := &catalogDownload{}
			// Both are written by this server: one that cannot be read tells nothing.
			if json.Unmarshal([]byte(d.Meta), &job) == nil {
				entry.Target = job.Target
			}
			if d.Note != "" && json.Unmarshal([]byte(d.Note), &entry.catalogResult) != nil {
				entry.catalogResult = catalogResult{}
			}
			v.Catalog, v.Note = entry, ""
		}
		if d.Status == db.StatusFailed && d.ErrorMessage == db.CancelledMessage {
			v.Status, v.ErrorMessage = statusCancelled, ""
		}
		active := d.Status == db.StatusPending || d.Status == db.StatusDownloading
		if active && s.worker != nil {
			if live, ok := s.worker.Live(d.ID); ok {
				v.BytesDownloaded, v.TotalBytes = live.BytesDownloaded, live.TotalBytes
				v.SpeedBPS, v.Finishing = live.SpeedBPS, live.Finishing
				if live.TotalBytes > 0 { // the stored progress moves in steps
					v.Progress = int(min(live.BytesDownloaded*100/live.TotalBytes, 100))
				}
			}
		}
		v.CanCancel = active && !v.Finishing && mayCancel(d.ID)
		return v
	}
	return view, mayCancel, nil
}

func (s *server) writeDownload(w http.ResponseWriter, ctx context.Context, status int, d db.Download) {
	view, _, err := s.downloadViewer(ctx)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, status, view(d))
}

// cancelDownload stops a queued or running download and answers with it. Doing
// it twice is not an error.
func (s *server) cancelDownload(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	if s.worker == nil {
		writeError(w, http.StatusServiceUnavailable, "downloads unavailable")
		return
	}
	// Once started, a disconnecting client must not leave it half done.
	ctx := context.WithoutCancel(r.Context())
	d, found, err := s.store.GetDownload(ctx, r.PathValue("downloadId"))
	if err != nil {
		internalError(w, err)
		return
	}
	if !found || d.GameID != gameID {
		writeError(w, http.StatusNotFound, "download not found")
		return
	}
	view, mayCancel, err := s.downloadViewer(ctx)
	if err != nil {
		internalError(w, err)
		return
	}
	if !mayCancel(d.ID) {
		writeError(w, http.StatusForbidden, "you can only cancel downloads of your own requests")
		return
	}
	_, err = s.worker.Cancel(ctx, d.ID)
	if errors.Is(err, downloader.ErrFinishing) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err == nil {
		d, _, err = s.store.GetDownload(ctx, d.ID)
	}
	if err != nil {
		internalError(w, err)
		return
	}
	if out := view(d); out.Status == statusCancelled {
		writeJSON(w, http.StatusOK, out)
	} else {
		writeError(w, http.StatusConflict, "download already finished")
	}
}
