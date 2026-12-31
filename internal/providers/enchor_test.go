package providers

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

const testID = "88c8f711b69068d130e0aac98f589dfa"

func fakeSNG(pairs ...string) []byte {
	var b bytes.Buffer
	b.WriteString("SNGPKG")
	b.Write(make([]byte, 4+16+8))
	binary.Write(&b, binary.LittleEndian, uint64(len(pairs)/2))
	for _, s := range pairs {
		binary.Write(&b, binary.LittleEndian, uint32(len(s)))
		b.WriteString(s)
	}
	b.Write(bytes.Repeat([]byte{0xAB}, 100_000))
	return b.Bytes()
}

func testProvider(t *testing.T, h http.HandlerFunc) *EnchorProvider {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	p := NewEnchorProvider()
	p.SearchBaseURL, p.FilesBaseURL, p.Client = srv.URL, srv.URL, srv.Client()
	return p
}

func serve(body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Write(body)
	}
}

func assertEmpty(t *testing.T, dir string) {
	t.Helper()
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestRegistry(t *testing.T) {
	r, p := NewRegistry(), NewEnchorProvider()
	r.Register(p)
	if got, ok := r.Get("clone-hero", "enchor"); !ok || got != SongProvider(p) {
		t.Fatal("registered provider not found")
	}
	if _, ok := r.Get("beat-saber", "enchor"); ok {
		t.Error("lookup must be scoped by game")
	}
	if len(r.List("clone-hero")) != 1 || len(r.List("beat-saber")) != 0 {
		t.Error("List must be scoped by game")
	}
}

func TestSearch(t *testing.T) {
	p := testProvider(t, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Search string
			Page   int
		}
		json.NewDecoder(r.Body).Decode(&req)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/search" || req.Search != "fire" || req.Page != 1 {
			t.Errorf("bad request: %s %s %+v", r.Method, r.URL.Path, req)
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"data":[{"md5":"`+testID+`","name":"Fire","artist":"A","album":null,
			"year":"2006","charter":"<color=#fa0>Neversoft</color>","song_length":1000,"hasVideoBackground":true}]}`)
	})
	page, err := p.Search(context.Background(), SearchQuery{Keyword: " fire "})
	want := []SearchResult{{ProviderID: "enchor", ProviderSongID: testID, Title: "Fire", Artist: "A",
		Year: "2006", Charter: "Neversoft", DurationMS: 1000, Features: Features{VideoBackground: ptr(true)},
		DirectDownload: true, DownloadHost: "127.0.0.1"}}
	if err != nil || !reflect.DeepEqual(page.Results, want) {
		t.Fatalf("got %+v, %v", page, err)
	}
}

func TestSearchEmptyQueryAndUpstreamError(t *testing.T) {
	calls := 0
	p := testProvider(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusInternalServerError)
	})
	if got, err := p.Search(context.Background(), SearchQuery{Keyword: "  "}); err != nil || len(got.Results) != 0 || calls != 0 {
		t.Errorf("empty query: %v, %v, %d calls", got, err, calls)
	}
	if _, err := p.Search(context.Background(), SearchQuery{Keyword: "x"}); err == nil {
		t.Error("want error on HTTP 500")
	}
}

func TestDownload(t *testing.T) {
	body := fakeSNG("name", `..\What? "Yes": <b>a|b*</b>`, "artist", "AC/DC", "charter", "<color=#fff>me</color>")
	p := testProvider(t, serve(body))
	dir := t.TempDir()
	var progress []int64
	path, err := p.Download(context.Background(), testID, dir, func(done, total int64) {
		if total != int64(len(body)) {
			t.Errorf("total = %d", total)
		}
		progress = append(progress, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "AC_DC - .._What_ _Yes__ a_b_ (me).sng"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, body) {
		t.Error("bytes differ")
	}
	if len(progress) == 0 || progress[len(progress)-1] != int64(len(body)) || !slices.IsSorted(progress) {
		t.Errorf("progress = %v", progress)
	}
	second, err := p.Download(context.Background(), testID, dir, nil)
	if err != nil || second == path {
		t.Errorf("collision: %q, %v", second, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Errorf("want 2 files, got %v", entries)
	}
}

func TestSongFileNameEdgeCases(t *testing.T) {
	for name, want := range map[string]string{"CON": "_CON.sng", " .. ": "id.sng", "": "id.sng"} {
		if got := songFileName(map[string]string{"name": name}, "id"); got != want {
			t.Errorf("songFileName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestDownloadFailuresLeaveNoFiles(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"http error": http.NotFound,
		"not sng":    serve([]byte("<html>oops</html>")),
		"truncated": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000")
			w.Write([]byte("SNGPKG"))
		},
	}
	for name, h := range handlers {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if _, err := testProvider(t, h).Download(context.Background(), testID, dir, nil); err == nil {
				t.Error("want error")
			}
			assertEmpty(t, dir)
		})
	}
	t.Run("bad id", func(t *testing.T) {
		if _, err := testProvider(t, http.NotFound).Download(context.Background(), "../etc", t.TempDir(), nil); err == nil {
			t.Error("want error")
		}
	})
}

func TestDownloadCancel(t *testing.T) {
	p := testProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write(make([]byte, 500))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := p.Download(ctx, testID, dir, func(int64, int64) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	assertEmpty(t, dir)
}

func TestMissingDifficulties(t *testing.T) {
	count := func(inst, diff string) noteCount { return noteCount{Instrument: inst, Difficulty: diff, Count: 1} }
	full := []noteCount{count("guitar", "expert"), count("guitar", "hard"), count("guitar", "medium"), count("guitar", "easy")}
	for name, tc := range map[string]struct {
		counts []noteCount
		want   string
	}{
		"unknown":     {nil, "nil"},
		"full":        {full, "false"},
		"expert only": {[]noteCount{count("guitar", "expert")}, "true"},
		"bass short":  {append([]noteCount{count("bass", "expert")}, full...), "true"},
		"hard source": {[]noteCount{count("bass", "hard")}, "true"},
		"drums only":  {[]noteCount{count("drums", "expert")}, "false"},
		"easy only":   {[]noteCount{count("guitar", "easy")}, "false"},
	} {
		got := "nil"
		if v := missingDifficulties(tc.counts); v != nil {
			got = fmt.Sprint(*v)
		}
		if got != tc.want {
			t.Errorf("%s: %s, want %s", name, got, tc.want)
		}
	}
}
