package server

import (
	"archive/zip"
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/sng/sngtest"
)

// setupImport returns the server signed in as an admin, and bare.
func setupImport(t *testing.T) (admin, bare http.Handler, store *db.DB, songs string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	songs = filepath.Join(t.TempDir(), "Songs")
	if err := os.Mkdir(songs, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": songs}}}
	bare = New(cfg, store)
	return asAdmin(t, store, bare), bare, store, songs
}

func chartZip(extra ...string) []byte {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	pairs := append([]string{"Fire/song.ini", "[song]\nname=Fire\nartist=Band\n", "Fire/notes.chart", "notes"}, extra...)
	for i := 0; i < len(pairs); i += 2 {
		f, _ := w.Create(pairs[i])
		io.WriteString(f, pairs[i+1])
	}
	w.Close()
	return out.Bytes()
}

type upload struct {
	name string
	data []byte
}

func importFiles(h http.Handler, header bool, files ...upload) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, importRequest(header, files...))
	return rec
}

func importAs(h http.Handler, token string, files ...upload) *httptest.ResponseRecorder {
	req := importRequest(true, files...)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func importRequest(header bool, files ...upload) *http.Request {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, file := range files {
		part, _ := form.CreateFormFile("files", file.name)
		part.Write(file.data)
	}
	form.Close()
	req := httptest.NewRequest("POST", gameURL+"library/import", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	if header {
		req.Header.Set(uploadHeader, "1")
	}
	return req
}

type imported struct {
	Results []importResult `json:"results"`
}

func librarySongs(t *testing.T, store *db.DB) []db.Song {
	t.Helper()
	songs, err := store.ListSongsByGame(t.Context(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	return songs
}

func TestImport(t *testing.T) {
	h, _, store, songs := setupImport(t)
	sngFile := sngtest.Build([]string{"name", "Water", "artist", "Band"}, sngtest.File{Name: "notes.mid", Data: []byte("notes")})

	got := decode[imported](t, importFiles(h, true, upload{"fire.zip", chartZip()}, upload{`C:\x\water.sng`, sngFile}), 200).Results
	if len(got) != 2 || got[0].Status != importImported || got[0].Title != "Fire" || got[1].Status != importImported || got[1].Title != "Water" {
		t.Fatalf("imported: %+v", got)
	}
	// Listed and hashed at once, so peers can take them.
	list := librarySongs(t, store)
	if len(list) != 2 || list[0].FileHash == "" || list[1].FileHash == "" {
		t.Fatalf("library: %+v", list)
	}

	again := decode[imported](t, importFiles(h, true, upload{"other name.zip", chartZip()}, upload{"w.sng", sngFile}), 200).Results
	if again[0].Status != importDuplicate || again[1].Status != importDuplicate || len(librarySongs(t, store)) != 2 {
		t.Errorf("again: %+v", again)
	}
	if entries, _ := os.ReadDir(songs); len(entries) != 2 {
		t.Errorf("songs folder: %v", entries)
	}
}

func TestImportRefusals(t *testing.T) {
	h, _, store, songs := setupImport(t)
	for _, test := range []struct {
		file upload
		code string
	}{
		{upload{"slip.zip", chartZip("../../evil.txt", "x")}, "import_unsafe"},
		{upload{"cut.zip", chartZip()[:40]}, "import_corrupt"},
		{upload{"bad.sng", []byte("SNGPKG")}, "import_corrupt"},
		{upload{"a.7z", []byte("7z\xbc\xaf\x27\x1c")}, "import_7z"},
		{upload{"a.rar", []byte("Rar!\x1a\x07")}, "import_rar"},
		{upload{"a.rb3con", []byte("CON ")}, "import_rb3con"},
		{upload{"a.txt", []byte("hello")}, "import_type"},
		{upload{"empty.zip", chartZip()[:0]}, "import_corrupt"},
	} {
		// A good file after a bad one is still imported.
		got := decode[imported](t, importFiles(h, true, test.file), 200).Results
		if len(got) != 1 || got[0].Status != importFailed || got[0].Code != test.code {
			t.Errorf("%s: %+v, want %s", test.file.name, got, test.code)
		}
	}
	if entries, _ := os.ReadDir(songs); len(entries) != 0 || len(librarySongs(t, store)) != 0 {
		t.Errorf("left %v", entries)
	}
	if entries, _ := os.ReadDir(filepath.Dir(songs)); len(entries) != 1 {
		t.Errorf("written outside: %v", entries)
	}
	mixed := decode[imported](t, importFiles(h, true, upload{"a.rar", nil}, upload{"fire.zip", chartZip()}), 200).Results
	if len(mixed) != 2 || mixed[0].Status != importFailed || mixed[1].Status != importImported {
		t.Errorf("mixed: %+v", mixed)
	}
}

func TestImportNeedsHeaderFileAndAdmin(t *testing.T) {
	h, bare, store, _ := setupImport(t)
	wantStatus(t, importFiles(h, false, upload{"fire.zip", chartZip()}), 403)
	wantStatus(t, importFiles(h, true), 400)
	_, token := newSession(t, store, "guest", db.RoleUser, time.Hour)
	// A complete upload, so that only the role can be what stops it.
	wantStatus(t, importAs(bare, token, upload{"fire.zip", chartZip()}), 403)
	wantStatus(t, importAs(bare, "", upload{"fire.zip", chartZip()}), 401)
	if len(librarySongs(t, store)) != 0 {
		t.Error("something was imported")
	}
}

func TestImportAfterDelete(t *testing.T) {
	h, _, store, _ := setupImport(t)
	decode[imported](t, importFiles(h, true, upload{"fire.zip", chartZip()}), 200)
	id := librarySongs(t, store)[0].ID
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("DELETE", gameURL+"songs/"+strconv.FormatInt(id, 10), nil))
	wantStatus(t, rec, 200)

	got := decode[imported](t, importFiles(h, true, upload{"fire.zip", chartZip()}), 200).Results
	if got[0].Status != importImported || len(librarySongs(t, store)) != 1 {
		t.Fatalf("after delete: %+v", got)
	}
	tombstones, err := store.ListTombstones(t.Context(), time.Time{})
	if err != nil || len(tombstones) != 0 {
		t.Errorf("a tombstone would delete it again on peers: %+v %v", tombstones, err)
	}
}
