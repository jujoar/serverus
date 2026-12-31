package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
)

type manifestPage struct {
	Songs        []manifestSong `json:"songs"`
	Total        int            `json:"total"`
	LibraryTotal int            `json:"library_total"`
	Page         *int           `json:"page"`
	PageSize     int            `json:"page_size"`
	TotalPages   int            `json:"total_pages"`
}

func TestManifestPages(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	for i := range 43 {
		artist := "Even"
		if i%2 == 1 {
			artist = "Odd"
		}
		if err := store.UpsertSong(context.Background(), db.Song{GameID: "clone-hero", Title: fmt.Sprintf("Song %02d", i),
			Artist: artist, FileType: "sng", FilePath: fmt.Sprintf("%d.sng", i), FileHash: "h"}); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": t.TempDir()}}}
	h := asAdmin(t, store, New(cfg, store))

	for _, tc := range []struct {
		query                          string
		songs, total, page, size, last int
		first                          string
	}{
		{"page=1&page_size=10", 10, 43, 1, 10, 5, "Song 00"},
		{"page=3&page_size=20", 3, 43, 3, 20, 3, "Song 40"},
		{"page=2&page_size=25", 18, 43, 2, 25, 2, "Song 25"},
		{"page=99&page_size=10", 3, 43, 5, 10, 5, "Song 40"},
		{"page=-1&page_size=7", 20, 43, 1, 20, 3, "Song 00"},
		{"page_size=10", 10, 43, 1, 10, 5, "Song 00"},
		{"page=x", 20, 43, 1, 20, 3, "Song 00"},
		{"page=1&page_size=10&q=+odd+", 10, 21, 1, 10, 3, "Song 01"},
		{"page=2&page_size=10&q=nothing", 0, 0, 1, 10, 1, ""},
	} {
		got := decode[manifestPage](t, request(h, "GET", gameURL+"manifest?"+tc.query), http.StatusOK)
		first := ""
		if len(got.Songs) > 0 {
			first = got.Songs[0].Title
		}
		if got.Page == nil || *got.Page != tc.page || len(got.Songs) != tc.songs || got.Total != tc.total ||
			got.LibraryTotal != 43 || got.PageSize != tc.size || got.TotalPages != tc.last || first != tc.first {
			t.Errorf("%s: %d songs from %q, %+v", tc.query, len(got.Songs), first, got)
		}
	}

	// Without page or page_size the whole library is listed, as before.
	all := decode[manifestPage](t, request(h, "GET", gameURL+"manifest"), http.StatusOK)
	if all.Page != nil || len(all.Songs) != 43 || all.Total != 43 {
		t.Errorf("unpaged: %d songs, page %v", len(all.Songs), all.Page)
	}
}
