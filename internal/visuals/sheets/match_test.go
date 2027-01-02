package sheets

import (
	"testing"
)

func TestParseOffset(t *testing.T) {
	for text, want := range map[string]int{"-3400": -3400, "27000": 27000, "+500": 500, "−250": -250,
		"1,500": 1500, " 40 ms ": 40, "27000.0": 27000, "0": 0} {
		if got := ParseOffset(text); got == nil || *got != want {
			t.Errorf("ParseOffset(%q) = %v, want %d", text, got, want)
		}
	}
	for _, text := range []string{"", "TBD", "1.5", "1:30", "999999999999"} {
		if got := ParseOffset(text); got != nil {
			t.Errorf("ParseOffset(%q) = %d, want none", text, *got)
		}
	}
}

func TestClassify(t *testing.T) {
	for raw, want := range map[string]string{
		"https://example.org/pack.zip":                HostDirect,
		"https://example.org/video.MP4?x=1":           HostDirect,
		"https://archive.org/download/item/file.bin":  HostDirect,
		"https://archive.org/details/item":            HostManual,
		"https://www.dropbox.com/s/abc/h.png?dl=0":    HostDirect,
		"https://drive.google.com/file/d/1AbC/view":   HostDrive,
		"https://drive.google.com/open?id=1AbC":       HostDrive,
		"https://drive.google.com/drive/folders/1AbC": HostManual,
		"https://mega.nz/file/a.zip":                  HostManual,
		"https://www.mediafire.com/file/a/b.zip":      HostManual,
		"https://example.org/page":                    HostManual,
		"https://youtu.be/dQw4w9WgXcQ":                HostYouTube,
		"https://www.youtube.com/playlist?list=PL123": HostManual,
		linked: HostSheet,
		"":     HostNone,
	} {
		if got, _ := Classify(raw); got != want {
			t.Errorf("Classify(%q) = %q, want %q", raw, got, want)
		}
		if Downloadable(raw) != (want == HostDirect || want == HostDrive) {
			t.Errorf("Downloadable(%q) disagrees", raw)
		}
	}
}

func TestSource(t *testing.T) {
	const id = "1AbCdEfGhIjKlMnOpQrStUvWxYz"
	export := "https://docs.google.com/spreadsheets/d/" + id + "/export?format=xlsx"
	for _, raw := range []string{linked, "https://docs.google.com/spreadsheets/d/" + id,
		"https://docs.google.com/spreadsheets/u/1/d/" + id + "/view?usp=sharing"} {
		if ref, ok := Source(raw); !ok || ref.ID != id || ref.Export != export {
			t.Errorf("Source(%q) = %+v, %v", raw, ref, ok)
		}
	}
	if ref, ok := Source("https://docs.google.com/spreadsheets/d/e/2PACX-" + id + "/pubhtml"); !ok ||
		ref.Export != "https://docs.google.com/spreadsheets/d/e/2PACX-"+id+"/pub?output=xlsx" {
		t.Errorf("published sheet = %+v, %v", ref, ok)
	}
	for _, raw := range []string{"https://docs.google.com.evil.example/spreadsheets/d/" + id,
		"https://docs.google.com/document/d/" + id, "https://docs.google.com/spreadsheets/d/../x",
		"file:///c:/x", id} {
		if _, ok := Source(raw); ok {
			t.Errorf("Source(%q) was accepted", raw)
		}
	}
}

func TestLibraryMatching(t *testing.T) {
	library := NewLibrary([]Song{
		{ID: 1, Title: "Don't Stop", Artist: "The Band", Charter: "Alice", Folder: true},
		{ID: 2, Title: "Dont Stop", Artist: "the band", Charter: "Bob", Folder: true},
		{ID: 3, Title: "Packed", Artist: "The Band", Charter: "Bob"},
	})
	for _, tc := range []struct {
		artist, title, charter string
		id                     int64
		charterMatch           bool
	}{
		{"THE BAND", "don’t stop", "Bob", 2, true},
		{"The Band", "Don't Stop!", "Alice & Carol", 1, true},
		{"The Band", "Don't Stop", "Nobody", 1, false},
		{"The Band", "Packed", "", 3, false},
	} {
		song, charter, ok := library.Find(tc.artist, tc.title, tc.charter)
		if !ok || charter != tc.charterMatch || (tc.charter != "Nobody" && song.ID != tc.id) {
			t.Errorf("Find(%q, %q, %q) = %+v, %v, %v", tc.artist, tc.title, tc.charter, song, charter, ok)
		}
	}
	for _, miss := range [][2]string{{"Other", "Don't Stop"}, {"", "Packed"}, {"The Band", ""}} {
		if _, _, ok := library.Find(miss[0], miss[1], ""); ok {
			t.Errorf("Find(%q) matched", miss)
		}
	}
}
