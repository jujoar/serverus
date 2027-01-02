package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"serverus/internal/config"
)

func TestMediaSyncSetting(t *testing.T) {
	h, _, _, path, admin, user := deleteSetup(t)
	const url = "/api/node/media-sync"
	view := func() map[string]bool {
		return decode[map[string]bool](t, send(h, "GET", url, admin, ""), http.StatusOK)
	}

	wantStatus(t, send(h, "GET", url, "", ""), http.StatusUnauthorized)
	wantStatus(t, send(h, "GET", url, user, ""), http.StatusForbidden)
	wantStatus(t, send(h, "PATCH", url, user, `{"sync_song_videos":true}`), http.StatusForbidden)
	// Every toggle is off until an admin turns it on.
	if got := view(); len(got) != 3 || got["sync_visuals_images"] || got["sync_visuals_videos"] || got["sync_song_videos"] {
		t.Fatalf("default %v", got)
	}

	// A form posted by another site carries no JSON content type.
	form := httptest.NewRequest("PATCH", url, strings.NewReader(`{"sync_song_videos":true}`))
	form.Header.Set("Content-Type", "text/plain")
	form.Header.Set("Authorization", "Bearer "+admin)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, form)
	wantStatus(t, rec, http.StatusUnsupportedMediaType)

	patch := func(body string) {
		t.Helper()
		req := httptest.NewRequest("PATCH", url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+admin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		wantStatus(t, rec, http.StatusOK)
	}
	patch(`{"sync_visuals_images":true,"sync_song_videos":true}`)
	patch(`{"sync_song_videos":false}`) // what is not sent stays
	if got := view(); !got["sync_visuals_images"] || got["sync_visuals_videos"] || got["sync_song_videos"] {
		t.Errorf("view %v", got)
	}
	saved, err := config.Load(path)
	if err != nil || saved.MediaSync != (config.MediaSync{VisualImages: true}) || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}
}
