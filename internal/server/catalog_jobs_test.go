package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"serverus/internal/config"
	st "serverus/internal/visuals/sheets/sheetstest"
	"serverus/internal/visuals/ytdlp"
)

func TestCatalogSheets(t *testing.T) {
	f := setupCatalog(t)
	if got := f.list(t, "view=videos"); got.Unread != len(builtinSheets) || len(got.Sheets) != 0 {
		t.Errorf("before anything is read = %+v", got)
	}
	added := f.addSheet(t, testSheetID, testWorkbook())
	if added.Layout != "mixed" || added.Items != 7 || added.URL != testSheet || added.Builtin {
		t.Fatalf("added = %+v", added)
	}
	videos := f.list(t, "view=videos&owned=1")
	if videos.Total != 2 || videos.Videos != 3 || videos.Owned != 2 || videos.Links != 4 {
		t.Fatalf("videos = %+v", videos)
	}
	if all := f.list(t, "view=videos&q=missing"); all.Total != 1 || all.Items[0].Song != nil || *all.Items[0].Offset != 100 {
		t.Errorf("search = %+v", all)
	}
	if packs := f.list(t, "view=links&target=pack"); packs.Total != 2 || packs.Items[0].Host != "drive" || packs.Items[1].Host != "folder" {
		t.Errorf("packs = %+v", packs)
	}
	path := "/api/visuals/catalog/sheets/" + added.ID
	// One of the built-in sheets answers; the others keep the refresh going.
	f.serve("/spreadsheets/d/"+builtinSheets[0].id+"/export", st.Build(st.Tab{Name: "Packs", Rows: [][]st.Cell{
		st.Row(st.T("Source"), st.T("Entire Set")),
		st.Row(st.T("Game One again"), st.L("Download", "https://drive.google.com/file/d/pack1/view")),
		st.Row(st.T("Game Two"), st.L("Download", "https://drive.google.com/file/d/pack2/view")),
		st.Row(st.L("Timecodes", testSheet)),
	}}))
	refreshed := decode[struct {
		Read   int
		Failed []refreshFailure
	}](t, sendJSON(f.admin, "POST", "/api/visuals/catalog/refresh", "{}"), http.StatusOK)
	if refreshed.Read != 2 || len(refreshed.Failed) != 2 || refreshed.Failed[0].Code != "catalog_private" {
		t.Errorf("refresh = %+v", refreshed)
	}
	// Its entries come first, a link both list once, and no link to a sheet
	// the catalog has.
	got := f.list(t, "view=links&page_size=25")
	if len(got.Sheets) != 2 || got.Videos != 3 || got.Links != 5 || got.Unread != 2 || got.Items[0].Title != "Game One again" {
		t.Errorf("after a refresh = %+v", got)
	}
	builtin := "/api/visuals/catalog/sheets/" + builtinSheets[0].id
	if rec := request(f.admin, "DELETE", builtin); rec.Code != http.StatusConflict {
		t.Errorf("removing a built-in sheet = %d %s", rec.Code, rec.Body)
	}
	if rec := sendJSON(f.admin, "POST", "/api/visuals/catalog/sheets", `{"url":"`+builtinSheets[0].url+`"}`); rec.Code != http.StatusConflict {
		t.Errorf("adding a built-in sheet = %d %s", rec.Code, rec.Body)
	}
	for body, want := range map[string]int{
		`{"url":"https://example.org/x.xlsx"}`:                                     http.StatusBadRequest,
		`{"url":"https://docs.google.com/spreadsheets/d/zzzzzzzzzzzzzzzzzzzzzzz"}`: http.StatusUnprocessableEntity,
	} {
		if rec := sendJSON(f.admin, "POST", "/api/visuals/catalog/sheets", body); rec.Code != want {
			t.Errorf("%s = %d %s", body, rec.Code, rec.Body)
		}
	}
	if rec := sendFile(f.admin, "/api/visuals/catalog/sheets", "x.xlsx", "a,b"); rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("an upload = %d", rec.Code)
	}
	if rec := request(f.bare, "POST", "/api/visuals/catalog/sheets"); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d", rec.Code)
	}
	if rec := request(f.admin, "DELETE", path); rec.Code != http.StatusOK {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	if got := f.list(t, "view=videos"); len(got.Sheets) != 1 || got.Videos != 0 {
		t.Errorf("after removal = %+v", got)
	}
}

func TestCatalogVideo(t *testing.T) {
	f := setupCatalog(t)
	f.upload(t)
	song := filepath.Join(f.songs, "Fire")
	id := f.item(t, "videos", "Fire", "")
	job := f.await(t, f.download(t, id, `{}`))
	if job.Status != "completed" || job.Catalog == nil || job.Catalog.Target != "video" || job.Catalog.Added != 1 {
		t.Fatalf("job = %+v", job)
	}
	if read(t, filepath.Join(song, "video.mp4")) != mp4Data || !strings.Contains(read(t, filepath.Join(song, "song.ini")), "video_start_time = -3400") {
		t.Errorf("song.ini = %q", read(t, filepath.Join(song, "song.ini")))
	}
	if got := f.list(t, "view=videos&q=fire").Items[0].Song; got.Video == nil || got.Video.StartMS != -3400 {
		t.Errorf("listed video = %+v", got.Video)
	}
	if left := tempFiles(t, f.songs, song); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	// The queue shows the song it became.
	downloads := decode[struct {
		Downloads []struct {
			Song *struct{ ID int64 }
			Gone bool
		}
	}](t, request(f.admin, "GET", "/api/games/clone-hero/downloads"), http.StatusOK)
	if len(downloads.Downloads) != 1 || downloads.Downloads[0].Song == nil || downloads.Downloads[0].Gone {
		t.Errorf("queue = %+v", downloads)
	}
	for _, tc := range []struct {
		title, code string
	}{{"Packed", "video_sng"}, {"Missing", "catalog_no_song"}} {
		rec := f.download(t, f.item(t, "videos", tc.title, ""), `{}`)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), tc.code) {
			t.Errorf("%s = %d %s", tc.title, rec.Code, rec.Body)
		}
	}
}

func TestCatalogVideoFailureAndRetry(t *testing.T) {
	f := setupCatalog(t)
	sheet := st.Build(st.Tab{Name: "Codes", Rows: [][]st.Cell{
		st.Row(st.T("Artist"), st.T("Song"), st.T("Offset"), st.T("Video Source")),
		st.Row(st.T("Band"), st.T("Fire"), st.T("5"), st.L("YouTube", "https://youtu.be/unavailabl1")),
	}})
	f.addSheet(t, testSheetID, sheet)
	id := f.item(t, "videos", "Fire", "")
	job := f.await(t, f.download(t, id, `{}`))
	if job.Status != "failed" || job.ErrorMessage != "catalog_download" || job.Catalog.Detail == "" {
		t.Fatalf("job = %+v %+v", job, job.Catalog)
	}
	// A retry keeps what the job was to do, even once the sheet is gone.
	retry := sendJSON(f.admin, "POST", "/api/games/clone-hero/downloads", `{"provider_id":"catalog","provider_song_id":"`+id+`","title":"Fire"}`)
	if job := f.await(t, retry); job.Status != "failed" || job.Catalog.Target != "video" {
		t.Errorf("retry = %+v", job)
	}
	if _, err := os.Stat(filepath.Join(f.songs, "Fire", "video.mp4")); !os.IsNotExist(err) {
		t.Error("a failed download left a video")
	}
}

func TestCatalogPackAndVisuals(t *testing.T) {
	f := setupCatalog(t)
	f.upload(t)
	f.serve("/drive/pack1", zipOf(map[string]string{"Set/Fire/video.mp4": mp4Data, "Set/Fire/song.ini": "[song]\nvideo_start_time=250\n",
		"Set/Other/video.mp4": mp4Data, "Set/Fire/notes.chart": "x"}))
	job := f.await(t, f.download(t, f.item(t, "links", "Game One", "Entire Set"), `{}`))
	if job.Status != "completed" || job.Catalog.Added != 1 || job.Catalog.Unmatched != 1 {
		t.Fatalf("pack = %+v %+v", job, job.Catalog)
	}
	song := filepath.Join(f.songs, "Fire")
	if read(t, filepath.Join(song, "video.mp4")) != mp4Data || !strings.Contains(read(t, filepath.Join(song, "song.ini")), "250") ||
		read(t, filepath.Join(song, "notes.chart")) != "notes" {
		t.Error("only the video and its offset are taken from a pack")
	}

	f.serve("/highways.zip", zipOf(map[string]string{"Neon/highway.webm": "webm", "flat.png": pngData, "readme.txt": "x", "__MACOSX/a.png": "x"}))
	if job := f.await(t, f.download(t, f.item(t, "links", "Highways", ""), `{}`)); job.Status != "completed" {
		t.Fatalf("highways = %+v", job)
	}
	if read(t, filepath.Join(f.custom, "Video Highways", "Neon", "highway.webm")) != "webm" ||
		read(t, filepath.Join(f.custom, "Highways", "flat.png")) != pngData {
		t.Error("highways are not where Clone Hero reads them")
	}
	// A direct file named without an extension goes by its first bytes.
	f.serve("/venue", []byte(mp4Data))
	venues := f.item(t, "links", "Venues", "")
	if rec := f.download(t, venues, `{}`); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "catalog_manual") {
		t.Errorf("a page address = %d %s", rec.Code, rec.Body)
	}
	if left := tempFiles(t, f.songs, f.custom, filepath.Join(f.custom, "Highways")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestCatalogReadOnlyAndTools(t *testing.T) {
	f := setupCatalog(t)
	f.upload(t)
	status := decode[ytdlp.Status](t, request(f.admin, "GET", "/api/visuals/tools/status"), http.StatusOK)
	if !status.Ready || status.YtDlp.Version != "2026.12.12" || status.Runtime.Name != "deno" {
		t.Errorf("status = %+v", status)
	}
	// Nothing is installed without the word "confirm".
	for _, body := range []string{`{}`, `{"confirm":false}`} {
		if rec := sendJSON(f.admin, "POST", "/api/visuals/tools/install", body); rec.Code != http.StatusBadRequest {
			t.Errorf("install %s = %d", body, rec.Code)
		}
	}
	if rec := request(f.admin, "POST", "/api/visuals/tools/install"); rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("install without JSON = %d", rec.Code)
	}
	if rec := request(f.bare, "GET", "/api/visuals/tools/status"); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d", rec.Code)
	}
	live := f.cfg.Live()
	live.SyncMode = config.SyncReadOnly
	f.cfg.SetLive(live)
	for _, title := range []string{"Fire", "Game One"} {
		view, label := "videos", ""
		if title == "Game One" {
			view, label = "links", "Entire Set"
		}
		if rec := f.download(t, f.item(t, view, title, label), `{}`); rec.Code != http.StatusForbidden {
			t.Errorf("%s on a read-only node = %d %s", title, rec.Code, rec.Body)
		}
	}
}
