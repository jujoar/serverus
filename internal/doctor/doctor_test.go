package doctor

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"serverus/internal/sng/sngtest"
)

const goodChart = "[Song]\n{\n}\n[ExpertSingle]\n{\n  0 = N 0 0\n}\n"

// lib builds a songs directory from slash paths; one ending in "/" is a folder.
func lib(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		dir := filepath.Dir(p)
		if rel[len(rel)-1] == '/' {
			dir = p
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if dir != p {
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

func ini(name, artist string) string {
	return "[song]\nname = " + name + "\nartist = " + artist + "\n"
}

// song adds a healthy folder song to files.
func song(files map[string]string, dir, name, artist, chart string) {
	files[dir+"/song.ini"] = ini(name, artist)
	files[dir+"/notes.chart"] = chart
	files[dir+"/song.ogg"] = "audio"
}

func pack(meta []string, names ...string) string {
	var list []sngtest.File
	for _, n := range names {
		data := "audio"
		if n == "notes.chart" {
			data = goodChart
		}
		list = append(list, sngtest.File{Name: n, Data: []byte(data)})
	}
	return string(sngtest.Build(meta, list...))
}

func scan(t *testing.T, root string) *Report {
	t.Helper()
	report, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestBrokenReasons(t *testing.T) {
	meta := []string{"name", "N", "artist", "A"}
	root := lib(t, map[string]string{
		"noini/notes.chart": goodChart, "noini/song.ogg": "a",
		"nameless/song.ini": "[song]\nartist = A\n", "nameless/notes.mid": "x", "nameless/guitar.mp3": "a",
		"silent/song.ini": ini("N", "A"), "silent/notes.chart": goodChart, "silent/preview.ogg": "a",
		"muted/song.ini": ini("N", "A"), "muted/notes.chart": goodChart, "muted/song.ogg": "",
		"nonotes/song.ini": ini("N", "A"), "nonotes/drums_2.opus": "a",
		"onlyini/song.ini": ini("N", "A"),
		"artonly/song.ini": ini("N", "A"), "artonly/album.png": "p",
		"empty/":             "",
		"audioonly/bass.wav": "a",
		"hiding/song.ini":    ini("N", "A"), "hiding/inner/song.ini": ini("I", "A"),
		"corrupt.sng":  "not a package",
		"short.sng":    pack(meta, "notes.chart", "song.ogg")[:60],
		"silent.sng":   pack(meta, "notes.chart"),
		"nonotes.sng":  pack(meta, "vocals.ogg"),
		"nameless.sng": pack([]string{"name", "N"}, "notes.chart", "song.ogg"),

		// None of these is broken.
		"Good/notes.chart": goodChart, "Good/song.ini": ini("Fine", "A"), "Good/Rhythm.OGG": "a",
		"good.sng":               pack(meta, "notes.chart", "song.opus"),
		"Pack/readme.txt":        "a pack",
		"Pack/preview.ogg":       "a",
		"Pack/theme.ogg":         "a",
		"Pack/Deep/song.ini":     ini("Deep", "A"),
		"Pack/Deep/notes.chart":  goodChart + "x",
		"Pack/Deep/keys.ogg":     "a",
		"Loose/song.ogg":         "a", // audio beside songs: a pack, not a song
		"Loose/In/song.ini":      ini("In", "A"),
		"Loose/In/notes.chart":   goodChart + "y",
		"Loose/In/song.ogg":      "a",
		"pictures/cover.png":     "p",
		".serverus-tmp/song.ini": "",
	})
	got := map[string][]string{}
	for _, s := range scan(t, root).Broken {
		got[s.Path] = s.Reasons
	}
	want := map[string][]string{
		"noini":        {MissingIni},
		"nameless":     {MissingMetadata},
		"silent":       {MissingAudio},
		"muted":        {MissingAudio},
		"nonotes":      {MissingNotes},
		"onlyini":      {IniOnly},
		"artonly":      {MissingNotes, MissingAudio},
		"empty":        {EmptyFolder},
		"audioonly":    {MissingIni, MissingNotes},
		"hiding":       {MissingNotes, MissingAudio, NestedSongs},
		"corrupt.sng":  {CorruptSng},
		"short.sng":    {CorruptSng},
		"silent.sng":   {MissingAudio},
		"nonotes.sng":  {MissingNotes},
		"nameless.sng": {MissingMetadata},
	}
	for path, reasons := range want {
		if !slices.Equal(got[path], reasons) {
			t.Errorf("%s: %v, want %v", path, got[path], reasons)
		}
	}
	for path, reasons := range got {
		if want[path] == nil {
			t.Errorf("%s wrongly flagged: %v", path, reasons)
		}
	}
}

func TestRemovable(t *testing.T) {
	root := lib(t, map[string]string{
		"Pack/A/song.ini": "", "Pack/B.sng": "x", "Lone/notes.mid": "n", "empty/": "", "docs/a.txt": "a",
		"hiding/song.ini": "", "hiding/in.sng": "x", "Pack/song.ogg": "a", ".serverus-x/a.sng": "x",
		"backup/song.ini": "", "backup/old/notes.chart": "x",
	})
	for rel, want := range map[string]bool{
		"Pack/A": true, "Pack/B.sng": true, "Lone": true, "empty": true, "backup": true,
		"Pack": false, "docs": false, "hiding": false, ".": false, "missing": false,
		"Pack/A/song.ini": false, ".serverus-x/a.sng": false,
	} {
		if got := Removable(root, rel); got != want {
			t.Errorf("Removable(%q) = %v, want %v", rel, got, want)
		}
	}
}
