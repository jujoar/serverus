package providers

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/downloader/resolve"
)

// A record with the types as the live site mixes them: numbers as text, [] for
// an empty object, and paths relative to the site.
func rvRecord(id, format, name, link, extra string) string {
	return `{"data":{"title":"Song data","artist":"Artist data","genre_id":"Metal","year":"1999","song_length":"200","album_art":"/assets/a.png","diff_guitar":"5"},
	"file":{"file_id":"` + id + `","gameformat":"` + format + `","file_name":"` + name + `","download_url":"` + link + `",
	"download_page_url_full":"https://rhythmverse.co/download/` + id + `","file_title":"<b>One</b>","file_artist":"Metallica",
	"file_album":"Justice","file_year":1988,"file_song_length":447,"charter":null,"author":{"name":"Charter"},
	"upload_date":"2023-11-03 15:15:27","update_date":"2024-11-25 02:48:57","album_art":"/assets/album_art/x #1.png",
	"diff_guitar":7,"diff_bass":"2","diff_drums":0,"diff_vocals":-1,
	"difficulties":{"guitar":{"e":1,"m":1,"h":1,"x":1,"all":1},"bass":{"x":1},"guitar_coop":[]}` + extra + `}}`
}

func rvBody(total int, records ...string) string {
	songs := "false"
	if len(records) > 0 {
		songs = "[" + strings.Join(records, ",") + "]"
	}
	return fmt.Sprintf(`{"status":"success","data":{"records":{"total_available":0,"total_filtered":%d},`+
		`"pagination":{"records":"25","page":"1"},"songs":%s}}`, total, songs)
}

// rvTest returns a provider of a server that answers every request with serve.
func rvTest(t *testing.T, serve http.HandlerFunc) (*RhythmVerseProvider, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(serve)
	t.Cleanup(ts.Close)
	p := NewRhythmVerseProvider()
	p.BaseURL, p.Spacing = ts.URL, 0
	p.Files = &resolve.Client{Transport: http.DefaultTransport} // the guard blocks loopback
	return p, ts
}

func replyWith(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }
}

func TestRhythmVerseSearch(t *testing.T) {
	var form map[string][]string
	var path, agent string
	p, ts := rvTest(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form, path, agent = r.PostForm, r.Method+" "+r.URL.Path, r.UserAgent()
		_, _ = io.WriteString(w, rvBody(100, rvRecord("f1", "ch", "One.zip", "/download_file/a/f1/One #1.zip", ""),
			rvRecord("f2", "gh3pc", "x.zip", "https://example.com/x.zip", ""), `{"data":false,"file":[]}`))
	})
	page, err := p.Search(t.Context(), SearchQuery{Keyword: " metallica ", Page: 2, Sort: "modified", Descending: true})
	if err != nil {
		t.Fatal(err)
	}
	if path != "POST /api/all/songfiles/search/live" || !strings.HasPrefix(agent, "Serverus/") {
		t.Errorf("request: %s %q", path, agent)
	}
	for field, want := range map[string]string{"text": "metallica", "page": "2", "records": "25", "data_type": "full",
		"sort[0][sort_by]": "update_date", "sort[0][sort_order]": "DESC"} {
		if got := strings.Join(form[field], ","); got != want {
			t.Errorf("form %s: %q, want %q", field, got, want)
		}
	}
	// Other games' formats and unreadable records are left out.
	if len(page.Results) != 1 || !page.HasMore {
		t.Fatalf("page: %+v", page)
	}
	r := page.Results[0]
	if r.ProviderID != "rhythmverse" || r.Title != "One" || r.Artist != "Metallica" || r.Album != "Justice" || r.Year != "1988" ||
		r.Charter != "Charter" || r.DurationMS != 447000 || r.ModifiedAt != "2024-11-25T02:48:57Z" || r.Genre != "Metal" {
		t.Errorf("metadata: %+v", r)
	}
	if want := ts.URL + "/assets/album_art/x%20%231.png"; r.AlbumArtURL != want {
		t.Errorf("art: %q, want %q", r.AlbumArtURL, want)
	}
	// Ratings are one above Clone Hero's; drums and vocals are no part.
	if len(r.Instruments) != 2 || r.Instruments[0].Name != "guitar" || *r.Instruments[0].Intensity != 6 || len(r.Instruments[0].Tracks) != 4 ||
		r.Instruments[0].Tracks[0].Difficulty != "expert" || r.Instruments[1].Name != "bass" || *r.Instruments[1].Intensity != 1 {
		t.Errorf("instruments: %+v", r.Instruments)
	}
	if r.MissingDifficulties == nil || !*r.MissingDifficulties {
		t.Errorf("bass has only Expert: %v", r.MissingDifficulties)
	}
	if !r.DirectDownload || r.DownloadHost != "RhythmVerse" || r.ExternalURL != "" {
		t.Errorf("hosted zip: %+v", r)
	}
}

func TestRhythmVerseHosts(t *testing.T) {
	cases := []struct {
		format, name, link string
		direct             bool
		host, manual, open string
	}{
		{"ch", "a.zip", "https://drive.google.com/file/d/abc123", true, "Google Drive", "", ""},
		{"ps", "a.sng", "https://www.dropbox.com/s/abc/a.sng?dl=0", true, "Dropbox", "", ""},
		{"ch", "a.zip", "https://files.catbox.moe/abc.zip", true, "files.catbox.moe", "", ""},
		{"ch", "a.zip", "https://mega.nz/file/abc#key", false, "MEGA", "", "https://mega.nz/file/abc#key"},
		{"ch", "a.zip", "https://www.mediafire.com/file/abc/a.zip", false, "MediaFire", "", "https://www.mediafire.com/file/abc/a.zip"},
		{"ch", "a.zip", "https://drive.google.com/drive/u/0/folders/abc", false, "Google Drive", "", "https://drive.google.com/drive/u/0/folders/abc"},
		{"ch", "a.rar", "https://drive.google.com/file/d/abc123", false, "Google Drive", ".rar", "https://drive.google.com/file/d/abc123"},
		{"ch", "a.7z", "/download_file/a/f/a.7z", false, "RhythmVerse", ".7z", "https://rhythmverse.co/download/f"},
		{"rb3xbox", "Loverman", "/download_file/a/f/Loverman", false, "RhythmVerse", "Rock Band", "https://rhythmverse.co/download/f"},
		{"rb3xbox", "song.rb3con", "https://files.catbox.moe/a.rb3con", false, "files.catbox.moe", "Rock Band", "https://files.catbox.moe/a.rb3con"},
		{"rv", "a.zip", "/download_file/a/f/a.zip", false, "RhythmVerse", "", "https://rhythmverse.co/download/f"},
		// Nothing but a plain web link is ever offered.
		{"ch", "a.zip", "javascript:alert(1)", false, "", "", "https://rhythmverse.co/download/f"},
		{"ch", "a.zip", "//evil.example/a.zip", false, "", "", "https://rhythmverse.co/download/f"},
		{"ch", "a.zip", "https://user@evil.example/a.zip", false, "", "", "https://rhythmverse.co/download/f"},
	}
	p := NewRhythmVerseProvider()
	for _, c := range cases {
		var s rvSong
		if err := s.File.UnmarshalJSON([]byte(`{"file_id":"f","gameformat":"` + c.format + `","file_name":"` + c.name +
			`","download_url":"` + c.link + `","download_page_url_full":"https://rhythmverse.co/download/f"}`)); err != nil {
			t.Fatal(err)
		}
		r, ok := p.result(s)
		if !ok || r.DirectDownload != c.direct || r.DownloadHost != c.host || r.ManualFormat != c.manual || r.ExternalURL != c.open {
			t.Errorf("%s %s: %v direct=%v host=%q manual=%q open=%q", c.format, c.link, ok, r.DirectDownload, r.DownloadHost, r.ManualFormat, r.ExternalURL)
		}
		want := ErrManualDownload
		if c.direct {
			want = nil
		}
		if err := p.Check(r.ProviderSongID); !errors.Is(err, want) || (want == nil && err != nil) {
			t.Errorf("%s: check %v, want %v", c.link, err, want)
		}
	}
}

func TestRhythmVerseSongIDs(t *testing.T) {
	p := NewRhythmVerseProvider()
	p.SetSecret("network key")
	id := p.seal("f1", "https://files.catbox.moe/a.zip", true)
	other := NewRhythmVerseProvider()
	other.SetSecret("network key")
	if err := other.Check(id); err != nil {
		t.Errorf("a node of the same network: %v", err)
	}
	body, sum, _ := strings.Cut(id, ".")
	forged := idText.EncodeToString([]byte("f1\n1\nhttps://evil.example/a.zip")) + "." + sum
	other.SetSecret("another network")
	for name, check := range map[string]error{
		"forged": p.Check(forged), "cut": p.Check(body), "junk": p.Check("abc.def"), "empty": p.Check(""), "other key": other.Check(id),
	} {
		if !errors.Is(check, ErrStaleSong) {
			t.Errorf("%s: %v", name, check)
		}
	}
	if _, err := p.Download(t.Context(), forged, t.TempDir(), nil); !errors.Is(err, ErrStaleSong) {
		t.Errorf("forged download: %v", err)
	}
}

func TestRhythmVerseQueries(t *testing.T) {
	var sent []string
	p, _ := rvTest(t, func(w http.ResponseWriter, r *http.Request) {
		sent = append(sent, r.FormValue("text"))
		_, _ = io.WriteString(w, rvBody(0, rvRecord("f1", "ch", "a.zip", "/download_file/a/f1/a.zip", "")))
	})
	for name, q := range map[string]SearchQuery{
		"short": {Keyword: "22"}, "only sorted": {Sort: "title"}, "only instrument": {Instrument: "guitar"},
	} {
		if _, err := p.Search(t.Context(), q); !errors.Is(err, ErrNeedsKeyword) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, q := range map[string]SearchQuery{
		"feature": {Keyword: "one", Features: []string{"open_notes"}}, "drums": {Keyword: "one", Instrument: "drums", Drums: "pro"},
	} {
		if _, err := p.Search(t.Context(), q); !errors.Is(err, ErrUnsupportedFilters) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(sent) != 0 {
		t.Fatalf("nothing is asked for what cannot be answered: %q", sent)
	}

	one, two, seven := 1.0, 2.0, 7.0
	five, six, year := 5, 6, 1990
	found := func(q SearchQuery) int {
		page, err := p.Search(t.Context(), q)
		if err != nil {
			t.Fatal(err)
		}
		return len(page.Results)
	}
	// The record is Metallica's "One", 7:27, of 1988: guitar 6, bass 1 (Expert only).
	for i, q := range []SearchQuery{
		{Artist: TextFilter{Value: "metal"}}, {Title: TextFilter{Value: "one", Exact: true}}, {Keyword: "on", Artist: TextFilter{Value: "Metallica"}},
		{Keyword: "one", Instrument: "guitar", Difficulty: "easy", MinIntensity: &six}, {Keyword: "one", Instrument: "bass", MaxIntensity: &five},
		{Keyword: "one", MinLength: &seven},
	} {
		if found(q) != 1 {
			t.Errorf("query %d should match: %+v", i, q)
		}
	}
	for i, q := range []SearchQuery{
		{Artist: TextFilter{Value: "metal", Exact: true}}, {Keyword: "one", Instrument: "drums"}, {Keyword: "one", Instrument: "bass", Difficulty: "easy"},
		{Keyword: "one", Instrument: "bass", MinIntensity: &five}, {Keyword: "one", Features: []string{"vocals"}},
		{Keyword: "one", MinLength: &one, MaxLength: &two}, {Keyword: "one", MinYear: &year}, {Keyword: "zz", Artist: TextFilter{Value: "Metallica"}},
	} {
		if found(q) != 0 {
			t.Errorf("query %d should not match: %+v", i, q)
		}
	}
	// A filter's name is searched for when there is no keyword to send.
	if sent[0] != "metal" || sent[2] != "Metallica" {
		t.Errorf("sent: %q", sent)
	}
}

func TestRhythmVerseFailures(t *testing.T) {
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
	}
	for name, c := range map[string]struct {
		serve http.HandlerFunc
		want  error
	}{
		"403":     {status(403), nil},
		"500":     {status(500), nil},
		"busy":    {status(429), ErrSearchBusy},
		"html":    {replyWith("<html>"), nil},
		"refused": {replyWith(`{"status":"error","error":{"message":"You need to provide a text"}}`), nil},
		// The body is read first: only then does a server see the client leave.
		"slow": {func(_ http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			<-r.Context().Done()
		}, ErrSearchTimeout},
	} {
		p, _ := rvTest(t, c.serve)
		p.Timeout = 200 * time.Millisecond
		_, err := p.Search(t.Context(), SearchQuery{Keyword: "one"})
		if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
			t.Errorf("%s: %v", name, err)
		}
	}
	p, _ := rvTest(t, replyWith(rvBody(0)))
	page, err := p.Search(t.Context(), SearchQuery{Keyword: "nothing"})
	if err != nil || len(page.Results) != 0 || page.HasMore {
		t.Errorf("songs false: %+v %v", page, err)
	}
}

func TestRhythmVerseSpacing(t *testing.T) {
	p, _ := rvTest(t, replyWith(rvBody(0)))
	p.Spacing = 60 * time.Millisecond
	start := time.Now()
	for range 3 {
		if _, err := p.Search(t.Context(), SearchQuery{Keyword: "one"}); err != nil {
			t.Fatal(err)
		}
	}
	if took := time.Since(start); took < 2*p.Spacing {
		t.Errorf("three searches took %v", took)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := p.Search(ctx, SearchQuery{Keyword: "one"}); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled: %v", err)
	}
}

func chartZip(t *testing.T, files ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range files {
		w, err := z.Create("One/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(w, "[song]\nname = One\nartist = Metallica\n")
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestRhythmVerseDownload(t *testing.T) {
	good, bad := chartZip(t, "song.ini", "notes.chart"), chartZip(t, "readme.txt")
	p, ts := rvTest(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good.zip":
			_, _ = w.Write(good)
		case "/bad.zip":
			_, _ = w.Write(bad)
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html>log in</html>")
		}
	})
	dir := t.TempDir()
	var done int64
	path, err := p.Download(t.Context(), p.seal("f", ts.URL+"/good.zip", true), dir, func(n, _ int64) { done = n })
	if err != nil || path != filepath.Join(dir, "One") || done != int64(len(good)) {
		t.Fatalf("download: %q %v, %d bytes", path, err, done)
	}
	if _, err := os.Stat(filepath.Join(path, "notes.chart")); err != nil {
		t.Error(err)
	}
	for name, id := range map[string]string{
		"no chart": p.seal("f", ts.URL+"/bad.zip", true), "web page": p.seal("f", ts.URL+"/page.zip", true),
		"manual": p.seal("f", ts.URL+"/good.zip", false),
	} {
		if _, err := p.Download(t.Context(), id, dir, nil); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("a failed download leaves nothing: %v", left)
	}
}
