package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/downcharter"
	"serverus/internal/scanner"
	"serverus/internal/sng/sngtest"
)

// fullChart is an expertChart with the other three difficulties.
func fullChart() string {
	return expertChart() + "[HardSingle]\n{\n  0 = N 0 0\n}\n[MediumSingle]\n{\n  0 = N 1 0\n}\n[EasySingle]\n{\n  0 = N 2 0\n}\n"
}

type chartsPage struct {
	Songs         []manifestSong `json:"songs"`
	Total         int            `json:"total"`
	LibraryTotal  int            `json:"library_total"`
	ChartsPending int            `json:"charts_pending"`
}

// chartLib holds a full and an Expert-only song, each as a folder and a .sng.
func chartLib(t *testing.T) downchartLib {
	t.Helper()
	root := t.TempDir()
	for name, chart := range map[string]string{"Expert": expertChart(), "Full": fullChart()} {
		write(t, filepath.Join(root, name, "song.ini"),
			"[song]\nname = "+name+" Folder\nsong_length = 201000\ndiff_guitar = 4\ndiff_bass = -1\n")
		write(t, filepath.Join(root, name, "notes.chart"), chart)
		write(t, filepath.Join(root, name+".sng"), string(sngtest.Build(
			[]string{"name", name + " Packed", "album", "Disc", "song_length", "99000", "diff_guitar", "2"},
			sngtest.File{Name: "notes.chart", Data: []byte(chart)})))
	}
	h, store, user, admin := moderation(t, root)
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	return downchartLib{h, store, root, user, admin}
}

func (l downchartLib) page(t *testing.T, token, query string) chartsPage {
	t.Helper()
	rec := send(l.h, "GET", "/api/games/clone-hero/manifest?page=1"+query, token, "")
	return decode[chartsPage](t, rec, http.StatusOK)
}

// summary renders a listed song as "guitar(4):expert,hard +".
func summary(song manifestSong) string {
	var out []string
	for _, i := range song.Instruments {
		rating := ""
		if i.Intensity != nil {
			rating = fmt.Sprint(*i.Intensity)
		}
		var levels []string
		for _, track := range i.Tracks {
			levels = append(levels, track.Difficulty)
		}
		out = append(out, i.Name+"("+rating+"):"+strings.Join(levels, ","))
	}
	if song.NeedsDownchart {
		out = append(out, "+")
	}
	return strings.Join(out, " ")
}

func titles(songs []manifestSong) (out []string) {
	for _, s := range songs {
		out = append(out, s.Title)
	}
	return out
}

const allLevels = "expert,hard,medium,easy"

func TestChartDetails(t *testing.T) {
	l := chartLib(t)
	got := l.page(t, l.user, "")
	want := map[string]string{
		"Expert Folder": "guitar(4):expert +", "Expert Packed": "guitar(2):expert +",
		"Full Folder": "guitar(4):" + allLevels, "Full Packed": "guitar(2):" + allLevels,
	}
	if len(got.Songs) != len(want) || got.ChartsPending != 0 {
		t.Fatalf("page: %+v", got)
	}
	for _, song := range got.Songs {
		if summary(song) != want[song.Title] {
			t.Errorf("%s: %q, want %q", song.Title, summary(song), want[song.Title])
		}
		wantDuration, wantAlbum := int64(201000), ""
		if song.FileType == "sng" {
			wantDuration, wantAlbum = 99000, "Disc"
		}
		if song.DurationMS != wantDuration || song.Album != wantAlbum {
			t.Errorf("%s: duration %d, album %q", song.Title, song.DurationMS, song.Album)
		}
	}

	stored, err := l.store.AllChartSurveys(context.Background())
	if err != nil || len(stored) != 4 {
		t.Fatalf("cache: %+v, %v", stored, err)
	}
	// The cache answers while the catalog lists the same fingerprint.
	write(t, filepath.Join(l.root, "Expert", "notes.chart"), fullChart())
	again := l.page(t, l.user, "&q=Expert+Folder")
	if summary(again.Songs[0]) != "guitar(4):expert +" {
		t.Errorf("not from the cache: %q", summary(again.Songs[0]))
	}

	missing := l.page(t, l.admin, "&missing=1")
	if !slices.Equal(titles(missing.Songs), []string{"Expert Folder", "Expert Packed"}) ||
		missing.Total != 2 || missing.LibraryTotal != 4 {
		t.Errorf("missing difficulties: %+v", titles(missing.Songs))
	}
	if one := l.page(t, l.admin, "&missing=1&q=packed"); !slices.Equal(titles(one.Songs), []string{"Expert Packed"}) {
		t.Errorf("missing with a filter: %+v", titles(one.Songs))
	}
}

func TestLibraryDownchart(t *testing.T) {
	l := chartLib(t)
	ctx := context.Background()
	l.page(t, l.user, "") // fills the cache
	for _, path := range []string{"Expert", "Expert.sng"} {
		before := l.song(t, path)
		if err := l.store.SetChartHashes(ctx, before, []string{"old"}, ""); err != nil {
			t.Fatal(err)
		}
		url := downchartURL(before.ID)
		wantStatus(t, send(l.h, "POST", url, "", ""), http.StatusUnauthorized)
		wantStatus(t, send(l.h, "POST", url, l.user, ""), http.StatusForbidden)

		rec := send(l.h, "POST", url, l.admin, "")
		got := decode[struct {
			Song      manifestSong
			Generated []struct{ Level string }
		}](t, rec, http.StatusOK)
		if got.Song.ID != before.ID || len(got.Generated) != 3 || got.Song.NeedsDownchart ||
			!strings.HasSuffix(summary(got.Song), ":"+allLevels) {
			t.Errorf("%s: %s", path, rec.Body)
		}
		after := l.song(t, path)
		if after.FileHash == before.FileHash || !after.ModifiedAt.After(before.ModifiedAt) {
			t.Errorf("%s: peers would not fetch it", path)
		}
		// The new chart is hashed at once, in place of what was cached for the old.
		if hashes, found, err := l.store.ChartHashes(ctx, after); err != nil || !found || hashes.MD5s[0] == "old" || len(hashes.SHA1) != 40 {
			t.Errorf("%s: stale chart hash %v, %v", path, hashes, err)
		}
		stored, err := l.store.AllChartSurveys(ctx)
		if row := stored[after.ID]; err != nil || row.NeedsDownchart || row.ModTime != after.ModTime ||
			row.Version != downcharter.SurveyVersion {
			t.Errorf("%s: cache %+v, %v", path, row, err)
		}
	}
	if left := l.page(t, l.admin, "&missing=1"); left.Total != 0 {
		t.Errorf("still missing: %+v", titles(left.Songs))
	}

	for _, path := range []string{"Expert", "Full", "Full.sng"} {
		before := l.song(t, path)
		rec := send(l.h, "POST", downchartURL(before.ID), l.admin, "")
		wantStatus(t, rec, http.StatusConflict)
		if !strings.Contains(rec.Body.String(), `"code":"downchart_complete"`) || l.song(t, path).FileHash != before.FileHash {
			t.Errorf("%s is already complete: %s", path, rec.Body)
		}
	}
	for _, name := range l.files(t) {
		if strings.Contains(name, scanner.TempPrefix) {
			t.Errorf("left behind: %s", name)
		}
	}
}

func TestChartsOnAMirror(t *testing.T) {
	l := chartLib(t)
	cfg := &config.Config{Mode: config.ModeNode, SyncMode: config.SyncReadOnly,
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": l.root}}}
	l.h = New(cfg, l.store)
	for _, song := range l.page(t, l.admin, "").Songs {
		if song.NeedsDownchart || len(song.Instruments) == 0 {
			t.Errorf("%s: %q", song.Title, summary(song))
		}
	}
	if got := l.page(t, l.admin, "&missing=1"); got.Total != 0 {
		t.Errorf("a mirror offers to generate: %+v", titles(got.Songs))
	}
	rec := send(l.h, "POST", downchartURL(l.song(t, "Expert").ID), l.admin, "")
	wantStatus(t, rec, http.StatusForbidden)
	if data, err := os.ReadFile(filepath.Join(l.root, "Expert", "notes.chart")); err != nil || string(data) != expertChart() {
		t.Error("a mirror changed its chart")
	}
}

// The history of what was played shows the same details.
func TestChartDetailsOfPlays(t *testing.T) {
	l := chartLib(t)
	rec := send(l.h, "POST", "/api/games/clone-hero/plays", l.user, `{"device_name":"phone","title":"Expert Folder","artist":"Unknown"}`)
	wantStatus(t, rec, http.StatusCreated)
	wantStatus(t, send(l.h, "POST", "/api/games/clone-hero/plays", l.user, `{"device_name":"phone","title":"Gone"}`), http.StatusCreated)

	got := decode[struct {
		Plays []playView
	}](t, send(l.h, "GET", "/api/games/clone-hero/plays", l.user, ""), http.StatusOK)
	shown := map[string]string{}
	for _, play := range got.Plays {
		shown[play.Title] = "none"
		if play.Song != nil {
			shown[play.Title] = fmt.Sprint(summary(*play.Song), " ", play.Song.DurationMS)
		}
	}
	if shown["Expert Folder"] != "guitar(4):expert + 201000" || shown["Gone"] != "none" {
		t.Errorf("plays: %+v", shown)
	}
}
