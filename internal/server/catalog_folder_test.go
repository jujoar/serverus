package server

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/visuals/mega/megatest"
	st "serverus/internal/visuals/sheets/sheetstest"
)

// driveFolder serves a Drive listing; a name ending in "/" is a folder.
func (f *catalogFixture) driveFolder(id string, entries ...[2]string) {
	page := `<div class="flip-entries">`
	for _, e := range entries {
		name, dir := strings.CutSuffix(e[1], "/")
		address := "https://drive.google.com/file/d/" + e[0] + "/view"
		if dir {
			address = "https://drive.google.com/drive/folders/" + e[0]
		}
		page += fmt.Sprintf(`<div class="flip-entry" id="entry-%s"><a href="%s" target="_blank"><div class="flip-entry-title">%s</div></a></div>`,
			e[0], address, html.EscapeString(name))
	}
	f.serve("/folder/"+id, []byte(page+"</div>"))
}

// packSheet is a sheet of one pack table and the links that follow it.
func packSheet(links map[string]string) []byte {
	rows := [][]st.Cell{st.Row(st.T("Source"), st.T("Singles"))}
	var names []string
	for name := range links {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		rows = append(rows, st.Row(st.T(name), st.L("Download", links[name])))
	}
	return st.Build(st.Tab{Name: "Packs", Rows: rows})
}

func (f *catalogFixture) get(t *testing.T, title, body string) finished {
	t.Helper()
	return f.await(t, f.download(t, f.item(t, "links", title, ""), body))
}

func TestCatalogDriveFolder(t *testing.T) {
	f := setupCatalog(t)
	f.addSheet(t, testSheetID, packSheet(map[string]string{
		"Singles": "https://drive.google.com/drive/folders/singles0001",
		"Sets":    "https://drive.google.com/drive/folders/setfolder01",
		"Gone":    "https://drive.google.com/drive/folders/missing0001",
	}))
	f.driveFolder("singles0001", [2]string{"category001", "Main Setlist/"})
	f.driveFolder("category001", [2]string{"songfire001", "Fire/"}, [2]string{"songother01", "Not Owned/"})
	f.driveFolder("songfire001", [2]string{"firevideo01", "video.webm"}, [2]string{"fireini0001", "song.ini"})
	f.driveFolder("songother01", [2]string{"othervideo1", "video.webm"})
	f.serve("/drive/firevideo01", []byte("the webm"))
	f.serve("/drive/fireini0001", []byte("[song]\nvideo_start_time = 900\n"))

	job := f.get(t, "Singles", `{}`)
	if job.Status != "completed" || job.Catalog.Added != 1 {
		t.Fatalf("singles = %+v %+v", job, job.Catalog)
	}
	song := filepath.Join(f.songs, "Fire")
	if read(t, filepath.Join(song, "video.webm")) != "the webm" || !strings.Contains(read(t, filepath.Join(song, "song.ini")), "900") {
		t.Errorf("song.ini = %q", read(t, filepath.Join(song, "song.ini")))
	}
	// Again: the song has its video, so nothing is downloaded.
	if job := f.get(t, "Singles", `{}`); job.Status != "completed" || job.Catalog.Added != 0 || job.Catalog.Skipped != 1 {
		t.Errorf("again = %+v %+v", job, job.Catalog)
	}
	if err := os.Remove(filepath.Join(song, "video.webm")); err != nil {
		t.Fatal(err)
	}
	f.driveFolder("setfolder01", [2]string{"basesetzip1", "Base Setlist.zip"})
	f.serve("/drive/basesetzip1", zipOf(map[string]string{"Set/Fire/video.mp4": mp4Data, "Set/Nobody/video.mp4": mp4Data}))
	if job := f.get(t, "Sets", `{}`); job.Status != "completed" || job.Catalog.Added != 1 || job.Catalog.Unmatched != 1 {
		t.Errorf("a folder of packs = %+v %+v", job, job.Catalog)
	}
	if job := f.get(t, "Gone", `{}`); job.Status != "failed" || job.ErrorMessage != "catalog_unshared" {
		t.Errorf("a folder that is gone = %+v", job)
	}
	if left := tempFiles(t, f.songs, song); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestCatalogMega(t *testing.T) {
	f := setupCatalog(t)
	pack := f.mega.AddFile("packfile1", "Performance.zip", zipOf(map[string]string{"Fire/video.mp4": mp4Data}))
	singles := f.mega.AddFolder("singles01", "Singles", []megatest.Node{
		{Handle: "cat000001", Name: "Main Setlist"},
		{Handle: "fire00001", Parent: "cat000001", Name: "Fire"},
		{Handle: "firevideo", Parent: "fire00001", Name: "video.webm", Content: []byte("mega webm")},
		{Handle: "othervid1", Parent: "cat000001", Name: "Nobody Knows.webm", Content: []byte("not owned")},
	})
	highways := f.mega.AddFolder("highway01", "Highways", []megatest.Node{
		{Handle: "neon00001", Name: "Neon"},
		{Handle: "neonvideo", Parent: "neon00001", Name: "highway.webm", Content: []byte("neon")},
		{Handle: "flatimage", Name: "flat.png", Content: []byte(pngData)},
		{Handle: "readme001", Name: "readme.txt", Content: []byte("no")},
	})
	f.addSheet(t, testSheetID, packSheet(map[string]string{"Pack": pack, "Singles": singles, "Highways": highways}))
	for _, item := range f.list(t, "view=links&page_size=25").Items {
		if item.Host != "mega" {
			t.Errorf("%s host = %s", item.Title, item.Host)
		}
	}
	video := filepath.Join(f.songs, "Fire", "video.webm")

	if job := f.get(t, "Singles", `{}`); job.Status != "completed" || job.Catalog.Added != 1 {
		t.Fatalf("singles = %+v %+v", job, job.Catalog)
	}
	// Only the video of an owned song is asked for.
	if read(t, video) != "mega webm" || !slices.Equal(f.mega.Downloaded, []string{"firevideo"}) {
		t.Errorf("downloaded %v", f.mega.Downloaded)
	}
	if err := os.Remove(video); err != nil {
		t.Fatal(err)
	}
	if job := f.get(t, "Pack", `{}`); job.Status != "completed" || job.Catalog.Added != 1 {
		t.Fatalf("pack = %+v %+v", job, job.Catalog)
	}
	if read(t, filepath.Join(f.songs, "Fire", "video.mp4")) != mp4Data {
		t.Error("the pack's video is not in the song")
	}
	if job := f.get(t, "Highways", `{}`); job.Status != "completed" || job.Catalog == nil {
		t.Fatalf("highways = %+v", job)
	}
	if read(t, filepath.Join(f.custom, "Video Highways", "Neon", "highway.webm")) != "neon" ||
		read(t, filepath.Join(f.custom, "Highways", "flat.png")) != pngData {
		t.Error("highways are not where Clone Hero reads them")
	}
	before := len(f.mega.Downloaded)
	if job := f.get(t, "Highways", `{}`); job.Status != "completed" || len(f.mega.Downloaded) != before {
		t.Errorf("highways again = %+v, downloaded %v", job, f.mega.Downloaded[before:])
	}

	f.mega.Quota = true
	if err := os.Remove(filepath.Join(f.songs, "Fire", "video.mp4")); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Pack", "Singles"} {
		if job := f.get(t, title, `{}`); job.Status != "failed" || job.ErrorMessage != "mega_quota" {
			t.Errorf("%s over quota = %+v", title, job)
		}
	}
	if left := tempFiles(t, f.songs, f.custom, filepath.Join(f.songs, "Fire")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}
