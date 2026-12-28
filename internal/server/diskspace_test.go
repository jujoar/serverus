package server

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"serverus/internal/diskspace"
)

func TestEnqueueWithoutDiskSpace(t *testing.T) {
	h, _ := setupQueue(t)
	old := checkSpace
	t.Cleanup(func() { checkSpace = old })
	checkSpace = func(string, uint64) error {
		return fmt.Errorf("%w: 3 MiB free", diskspace.ErrInsufficientSpace)
	}

	rec := post(h, `{"provider_song_id":"s1"}`)
	got := decode[map[string]string](t, rec, http.StatusInsufficientStorage)
	if !strings.Contains(got["error"], "insufficient disk space") {
		t.Fatalf("unclear error: %v", got)
	}
	list := decode[map[string]any](t, request(h, "GET", gameURL+"downloads"), http.StatusOK)
	if n := len(list["downloads"].([]any)); n != 0 {
		t.Fatalf("%d downloads were queued", n)
	}
}
