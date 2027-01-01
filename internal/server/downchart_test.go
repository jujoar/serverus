package server

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
	"serverus/internal/scanner"
)

// expertChart is an Expert-only guitar chart.
func expertChart() string {
	var b strings.Builder
	b.WriteString("[Song]\n{\n  Resolution = 192\n}\n[ExpertSingle]\n{\n")
	for i := range 64 {
		fmt.Fprintf(&b, "  %d = N %d 0\n", i*96, i%5)
	}
	b.WriteString("}\n")
	return b.String()
}

type downchartLib struct {
	h           http.Handler
	store       *db.DB
	root        string
	user, admin string
}

func newDownchartLib(t *testing.T) downchartLib {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "Song", "song.ini"), "name=Song")
	write(t, filepath.Join(root, "Song", "notes.chart"), expertChart())
	write(t, filepath.Join(root, "Broken", "song.ini"), "name=Broken")
	write(t, filepath.Join(root, "Broken", "notes.chart"), expertChart()+"[ExpertSingle]\n{\n}\n")
	h, store, user, admin := moderation(t, root)
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	return downchartLib{h, store, root, user, admin}
}

func (l downchartLib) song(t *testing.T, path string) db.Song {
	t.Helper()
	songs, err := l.store.ListSongsByGame(context.Background(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(songs, func(s db.Song) bool { return s.FilePath == path })
	if i < 0 {
		t.Fatalf("no song %s", path)
	}
	return songs[i]
}

// files lists the library, to show that no temporary or backup file stays.
func (l downchartLib) files(t *testing.T) (out []string) {
	t.Helper()
	err := fs.WalkDir(os.DirFS(l.root), ".", func(p string, d fs.DirEntry, err error) error {
		if p != "." {
			out = append(out, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (l downchartLib) notes(t *testing.T, song string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(l.root, song, "notes.chart"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func downchartURL(id int64) string { return fmt.Sprintf("/api/games/clone-hero/songs/%d/downchart", id) }

type downchartReport struct {
	Format    string `json:"format"`
	Supported bool   `json:"supported"`
	ReadOnly  bool   `json:"read_only"`
	Files     []struct {
		Instruments []struct {
			Instrument        string
			Authored, Missing []string
		}
	} `json:"files"`
}

func TestDownchart(t *testing.T) {
	l := newDownchartLib(t)
	before, listing := l.song(t, "Song"), l.files(t)
	url := downchartURL(before.ID)

	for _, method := range []string{"GET", "POST"} {
		wantStatus(t, send(l.h, method, url, "", ""), http.StatusUnauthorized)
		wantStatus(t, send(l.h, method, url, l.user, ""), http.StatusForbidden)
		wantStatus(t, send(l.h, method, downchartURL(999), l.admin, ""), http.StatusNotFound)
	}
	inspect := func() downchartReport {
		rec := send(l.h, "GET", url, l.admin, "")
		wantStatus(t, rec, http.StatusOK)
		return decodeJSON[downchartReport](t, rec.Body.Bytes())
	}
	got := inspect()
	guitar := got.Files[0].Instruments[0]
	if got.Format != "folder" || !got.Supported || got.ReadOnly || guitar.Instrument != "guitar" ||
		!slices.Equal(guitar.Missing, []string{"Hard", "Medium", "Easy"}) {
		t.Fatalf("report: %+v", got)
	}

	wantStatus(t, send(l.h, "POST", url, l.admin, `{"levels":["Expert"]}`), http.StatusBadRequest)
	wantStatus(t, send(l.h, "POST", url, l.admin, `{"file_hash":"old"}`), http.StatusConflict)
	if l.notes(t, "Song") != expertChart() {
		t.Fatal("a refused request changed the chart")
	}

	type result struct {
		FileHash  string `json:"file_hash"`
		Generated []struct{ Level string }
	}
	generate := func(body string) result {
		rec := send(l.h, "POST", url, l.admin, body)
		wantStatus(t, rec, http.StatusOK)
		return decodeJSON[result](t, rec.Body.Bytes())
	}
	first := generate(`{"levels":["easy"],"file_hash":"` + before.FileHash + `"}`)
	after := l.song(t, "Song")
	if len(first.Generated) != 1 || first.Generated[0].Level != "Easy" || first.FileHash != after.FileHash ||
		after.FileHash == before.FileHash || !after.ModifiedAt.After(before.ModifiedAt) || after.ID != before.ID {
		t.Fatalf("result %+v, song before %+v after %+v", first, before, after)
	}
	if rest := generate(""); len(rest.Generated) != 2 { // every level still missing
		t.Fatalf("generated %+v", rest)
	}
	full := l.notes(t, "Song")
	rec := send(l.h, "POST", url, l.admin, "")
	wantStatus(t, rec, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), `"code":"downchart_complete"`) || l.notes(t, "Song") != full {
		t.Fatalf("already full: %s", rec.Body)
	}
	if got := inspect().Files[0].Instruments[0]; len(got.Missing) != 0 {
		t.Fatalf("still missing %v", got.Missing)
	}
	if now := l.files(t); !slices.Equal(now, listing) {
		t.Errorf("files %v, want %v", now, listing)
	}
}

func TestDownchartUnsupported(t *testing.T) {
	l := newDownchartLib(t)
	before, original, listing := l.song(t, "Broken"), l.notes(t, "Broken"), l.files(t)

	rec := send(l.h, "GET", downchartURL(before.ID), l.admin, "")
	wantStatus(t, rec, http.StatusOK)
	if got := decodeJSON[downchartReport](t, rec.Body.Bytes()); got.Supported {
		t.Errorf("report: %+v", got)
	}
	rec = send(l.h, "POST", downchartURL(before.ID), l.admin, "")
	wantStatus(t, rec, http.StatusUnprocessableEntity)
	if !strings.Contains(rec.Body.String(), "unsupported chart") {
		t.Errorf("error: %s", rec.Body)
	}
	if l.notes(t, "Broken") != original || l.song(t, "Broken").FileHash != before.FileHash ||
		!slices.Equal(l.files(t), listing) {
		t.Error("the song was touched")
	}
}

func TestDownchartReadOnly(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "Song", "song.ini"), "name=Song")
	write(t, filepath.Join(root, "Song", "notes.chart"), expertChart())
	_, store, _, admin := moderation(t, root)
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeNode, SyncMode: config.SyncReadOnly,
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": root}}}
	l := downchartLib{h: New(cfg, store), store: store, root: root, admin: admin}
	url := downchartURL(l.song(t, "Song").ID)

	rec := send(l.h, "GET", url, admin, "")
	wantStatus(t, rec, http.StatusOK)
	if got := decodeJSON[downchartReport](t, rec.Body.Bytes()); !got.ReadOnly || !got.Supported {
		t.Errorf("report: %+v", got)
	}
	wantStatus(t, send(l.h, "POST", url, admin, ""), http.StatusForbidden)
	if l.notes(t, "Song") != expertChart() {
		t.Error("a mirror changed its chart")
	}
	rec = send(l.h, "GET", "/api/config/status", admin, "")
	if !strings.Contains(rec.Body.String(), `"read_only":true`) {
		t.Errorf("config status: %s", rec.Body)
	}
}

func TestDownchartRestore(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.chart")
	write(t, target, "original")
	backup, err := backupFiles(root, []string{target})
	if err != nil {
		t.Fatal(err)
	}
	if err := backup.restore(); err != nil { // nothing replaced yet
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "new"), "changed")
	if err := os.Rename(filepath.Join(root, "new"), target); err != nil {
		t.Fatal(err)
	}
	if err := backup.restore(); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != "original" {
		t.Errorf("restored %q, %v", b, err)
	}
}

func TestDownloadCarriesDownchartChoice(t *testing.T) {
	h, _ := setupQueue(t)
	got := decode[downloadView](t, post(h, `{"provider_song_id":"s1","downchart":true}`), 202)
	if !got.Downchart {
		t.Errorf("queued: %+v", got)
	}
	got = decode[downloadView](t, post(h, `{"provider_song_id":"s2"}`), 202)
	if got.Downchart {
		t.Errorf("queued: %+v", got)
	}

	root := t.TempDir()
	_, store, user, admin := moderation(t, root)
	for _, tc := range []struct {
		syncMode, body string
		status         int
	}{
		{config.SyncReadWrite, `{"downchart":true}`, http.StatusOK},
		{config.SyncReadOnly, `{"downchart":true}`, http.StatusForbidden},
	} {
		dirs := map[string]string{"clone-hero": root}
		cfg := &config.Config{Mode: config.ModeNode, SyncMode: tc.syncMode, Server: &config.ServerConfig{SongsDirs: dirs}}
		h := withQueue(cfg, store, dirs)
		rec := send(h, "POST", gameURL+"requests", user, `{"provider_song_id":"`+tc.syncMode+`"}`)
		wantStatus(t, rec, http.StatusCreated)
		id := decodeJSON[requestView](t, rec.Body.Bytes()).ID
		rec = send(h, "POST", gameURL+"requests/"+id+"/approve", admin, tc.body)
		wantStatus(t, rec, tc.status)
		if tc.status == http.StatusOK {
			d, _, err := store.GetDownload(context.Background(), decodeJSON[requestView](t, rec.Body.Bytes()).DownloadID)
			if err != nil || !d.Downchart {
				t.Errorf("download %+v, %v", d, err)
			}
		}
	}
}

func withQueue(cfg *config.Config, store *db.DB, dirs map[string]string) http.Handler {
	registry := providers.NewRegistry()
	registry.Register(providers.NewEnchorProvider())
	return New(cfg, store, WithDownloads(registry, downloader.New(store, registry, dirs)))
}
