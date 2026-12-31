package doctor

import (
	"reflect"
	"slices"
	"testing"

	"serverus/internal/sng/sngtest"
)

func paths(g Group) (list []string) {
	for _, c := range g.Copies {
		list = append(list, c.Path)
	}
	return list
}

func TestDuplicateGroups(t *testing.T) {
	files := map[string]string{}
	// The same notes under unrelated names.
	song(files, "a/First", "First", "One", goodChart+"same")
	song(files, "b/Other name", "Totally different", "Someone", goodChart+"same")
	// The same artist and title, written differently; 2x bass apart.
	song(files, "Song", "The Song!", "Band & Co", goodChart+"1")
	song(files, "Song (copy)", "<b>the song</b>", "band and co", goodChart+"2")
	song(files, "Song 2x", "The Song (2x Bass Pedal)", "Band & Co", goodChart+"3")
	song(files, "Song [2x]", "The Song", "Band & Co", goodChart+"4")
	// A .sng beside a folder.
	files["mix.sng"] = string(sngtest.Build([]string{"name", "Mix", "artist", "M"},
		sngtest.File{Name: "notes.chart", Data: []byte(goodChart + "5")}, sngtest.File{Name: "song.ogg", Data: []byte("a")}))
	song(files, "Mix folder", "mix", "m", goodChart+"6")
	// Unique, and unnamed ones that must not be grouped by name.
	song(files, "Unique", "Unique", "U", goodChart+"7")
	song(files, "unnamed1", "", "", goodChart+"8")
	song(files, "unnamed2", "", "", goodChart+"9")

	groups := scan(t, lib(t, files)).Duplicates
	var got [][]string
	var reasons [][]string
	for _, g := range groups {
		got = append(got, paths(g))
		reasons = append(reasons, g.Reasons)
		for i, c := range g.Copies {
			if c.Recommended != (i == 0) {
				t.Errorf("%s recommended = %v", c.Path, c.Recommended)
			}
		}
	}
	want := [][]string{
		{"a/First", "b/Other name"},
		{"mix.sng", "Mix folder"},
		{"Song 2x", "Song [2x]"},
		{"Song", "Song (copy)"},
	}
	wantReasons := [][]string{{SameNotes}, {SameName}, {SameName}, {SameName}}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(reasons, wantReasons) {
		t.Fatalf("groups %q %v", got, reasons)
	}
}

func TestRanking(t *testing.T) {
	const full = "[ExpertSingle]\n{\n0 = N 0 0\n}\n[HardSingle]\n{\n0 = N 0 0\n}\n[ExpertDoubleBass]\n{\n0 = N 0 0\n}\n"
	const two = "[ExpertSingle]\n{\n0 = N 0 0\n}\n[HardSingle]\n{\n0 = N 0 0\n}\n"
	const one = "[ExpertSingle]\n{\n0 = N 0 0\n}\n[HardSingle]\n{\n}\n"
	files := map[string]string{}
	song(files, "Most instruments", "S", "A", full)
	song(files, "More levels", "S", "A", two)
	song(files, "Extras", "S", "A", one)
	files["Extras/album.jpg"], files["Extras/video.mp4"], files["Extras/guitar.ogg"] = "p", "v", "a"
	song(files, "Plain", "S", "A", one+" ")
	song(files, "Plain (1)", "S", "A", one+"  ")
	song(files, "deep/er/Plain", "S", "A", one+"   ")
	// Broken goes last, however rich.
	files["Broken/song.ini"], files["Broken/notes.chart"] = ini("S", "A"), full+" "

	groups := scan(t, lib(t, files)).Duplicates
	want := []string{"Most instruments", "More levels", "Extras", "Plain", "deep/er/Plain", "Plain (1)", "Broken"}
	if len(groups) != 1 || !slices.Equal(paths(groups[0]), want) {
		t.Fatalf("order %v", groups)
	}
	extras := groups[0].Copies[2]
	if extras.Stems != 2 || !extras.Art || !extras.Video || extras.Lyrics || extras.Size == 0 {
		t.Errorf("extras %+v", extras)
	}
}

func TestTracks(t *testing.T) {
	// A .mid with PART DRUMS playing expert, and PART VOCALS.
	track := func(name string, pitch byte) string {
		body := "\x00\xff\x03" + string(rune(len(name))) + name +
			"\x00\x90" + string([]byte{pitch, 100}) + "\x10" + string([]byte{pitch, 0}) + "\x00\xf0\x01\xf7\x00\xc0\x05\x00\xff\x2f\x00"
		return "MTrk\x00\x00\x00" + string([]byte{byte(len(body))}) + body
	}
	mid := "MThd\x00\x00\x00\x06\x00\x01\x00\x03\x01\xe0" + track("PART DRUMS", 96) + track("PART VOCALS", 60) + track("PART BASS", 72)
	got, lyrics := tracks(map[string][]byte{"notes.mid": []byte(mid)}, map[string]string{"diff_guitar": "3"})
	want := []Track{{"bass", []string{"medium"}}, {"drums", []string{"expert"}}, {"vocals", []string{}}}
	if !lyrics || !reflect.DeepEqual(got, want) {
		t.Errorf("mid: %v %v", got, lyrics)
	}
	// Lyrics of a .chart, and the ratings of the song.ini when notes tell nothing.
	got, lyrics = tracks(map[string][]byte{"notes.chart": []byte("[Events]\n{\n0 = E \"lyric La\"\n}\n")},
		map[string]string{"diff_guitar": "3", "diff_bass": "-1", "diff_keys": "0"})
	if !lyrics || !reflect.DeepEqual(got, []Track{{"guitar", []string{}}, {"keys", []string{}}}) {
		t.Errorf("fallback: %v %v", got, lyrics)
	}
	// Garbage is not followed.
	for _, data := range []string{"MThd", "MThd\x00\x00\x00\x06\x00\x01\x00\x01\x01\xe0MTrk\xff\xff\xff\xff\x00\xff\x03\x7f", "x"} {
		tracks(map[string][]byte{"notes.mid": []byte(data)}, nil)
	}
}
