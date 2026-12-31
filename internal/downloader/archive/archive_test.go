package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"serverus/internal/downloader/resolve"
	"serverus/internal/scanner"
	"serverus/internal/sng/sngtest"
)

const ini = "[song]\nname=Fire\nartist=Some Band\ncharter=<color=#fa0>Someone</color>\n"

// zipOf builds an archive from name and content pairs.
func zipOf(pairs ...string) []byte {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for i := 0; i < len(pairs); i += 2 {
		f, err := w.Create(pairs[i])
		if err != nil {
			panic(err)
		}
		io.WriteString(f, pairs[i+1])
	}
	w.Close()
	return out.Bytes()
}

func sngOf(title string, files ...string) []byte {
	var list []sngtest.File
	for _, name := range files {
		list = append(list, sngtest.File{Name: name, Data: []byte("data")})
	}
	return sngtest.Build([]string{"name", title, "artist", "Some Band"}, list...)
}

// tree lists the files below dir, temp ones included.
func tree(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found = append(found, p)
		}
		return err
	})
	return found
}

// install stages and commits data, called name, into songs.
func install(t *testing.T, songs, name string, data []byte) (string, error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "upload")
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	staged, err := Stage(context.Background(), file, name, songs)
	if err != nil {
		return "", err
	}
	defer staged.Discard()
	return staged.Commit()
}

func TestInstall(t *testing.T) {
	sngData := sngOf("Fire", "notes.mid", "song.opus")
	tests := []struct {
		what, name string
		data       []byte
		want       []string
	}{
		{"a .sng, named by its metadata", "x.sng", sngData, []string{"Some Band - Fire.sng"}},
		{"a folder in a zip", "pack.zip",
			zipOf("My Song/song.ini", ini, "My Song/notes.chart", "n", "My Song/audio/x.ogg", "a", "readme.txt", "r", "__MACOSX/My Song/._song.ini", "j", "My Song/.DS_Store", "j"),
			[]string{"My Song/audio/x.ogg", "My Song/notes.chart", "My Song/song.ini"}},
		{"a chart at the root", "download.zip", zipOf("Song.INI", ini, "Notes.MID", "n"),
			[]string{"Some Band - Fire (Someone)/Notes.MID", "Some Band - Fire (Someone)/Song.INI"}},
		{"several charts", "Big Pack.zip",
			zipOf("Pack/A/song.ini", ini, "Pack/A/notes.chart", "n", "Pack/B/song.ini", ini, "Pack/B/notes.mid", "n", "Pack/c.sng", string(sngData), "Pack/list.txt", "x"),
			[]string{"Big Pack/A/notes.chart", "Big Pack/A/song.ini", "Big Pack/B/notes.mid", "Big Pack/B/song.ini", "Big Pack/c.sng"}},
		{"only a .sng inside", "y.zip", zipOf("deep/er/z.sng", string(sngData)), []string{"Some Band - Fire.sng"}},
		{"names Windows refuses", "n.zip", zipOf("Who? Me: <b>/song.ini", ini, "Who? Me: <b>/notes.chart", "n", "Who? Me: <b>/CON.txt", "c"),
			[]string{"Who_ Me_/_CON.txt", "Who_ Me_/notes.chart", "Who_ Me_/song.ini"}},
		{"backslashes", "b.zip", zipOf(`S\song.ini`, ini, `S\notes.chart`, "n"), []string{"S/notes.chart", "S/song.ini"}},
	}
	for _, test := range tests {
		songs := t.TempDir()
		if _, err := install(t, songs, test.name, test.data); err != nil {
			t.Errorf("%s: %v", test.what, err)
			continue
		}
		if got := tree(t, songs); !slices.Equal(got, test.want) {
			t.Errorf("%s: %q", test.what, got)
		}
		// A scan finds what was added.
		if found, err := scanner.ScanDir("clone-hero", songs); err != nil || len(found) == 0 {
			t.Errorf("%s: scan found %d, %v", test.what, len(found), err)
		}
	}
}

func TestInstallNeverReplaces(t *testing.T) {
	songs := t.TempDir()
	for range 3 {
		if _, err := install(t, songs, "x.zip", zipOf("S/song.ini", ini, "S/notes.chart", "n")); err != nil {
			t.Fatal(err)
		}
		if _, err := install(t, songs, "x.sng", sngOf("Fire", "notes.chart")); err != nil {
			t.Fatal(err)
		}
	}
	got := tree(t, songs)
	for _, want := range []string{"S/song.ini", "S (2)/song.ini", "S (3)/song.ini", "Some Band - Fire.sng", "Some Band - Fire (2).sng", "Some Band - Fire (3).sng"} {
		if !slices.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
}

func TestRefused(t *testing.T) {
	chart := []string{"S/song.ini", ini, "S/notes.chart", "n"}
	with := func(extra ...string) []byte { return zipOf(append(slices.Clone(chart), extra...)...) }
	var link bytes.Buffer
	w := zip.NewWriter(&link)
	header := &zip.FileHeader{Name: "S/link"}
	header.SetMode(fs.ModeSymlink | 0o777)
	f, _ := w.CreateHeader(header)
	io.WriteString(f, `C:\Windows`)
	w.Close()
	damaged := with()
	damaged = damaged[:len(damaged)/2]

	tests := []struct {
		what, name string
		data       []byte
		code       string
	}{
		{"parent path", "a.zip", with("../evil.txt", "x"), CodeUnsafe},
		{"parent path inside", "a.zip", with("S/../../evil.txt", "x"), CodeUnsafe},
		{"backslash parent", "a.zip", with(`S\..\..\evil.txt`, "x"), CodeUnsafe},
		{"absolute path", "a.zip", with("/evil.txt", "x"), CodeUnsafe},
		{"drive letter", "a.zip", with("C:/evil.txt", "x"), CodeUnsafe},
		{"UNC path", "a.zip", with(`\\server\share\evil.txt`, "x"), CodeUnsafe},
		{"symlink", "a.zip", link.Bytes(), CodeUnsafe},
		{"same name twice", "a.zip", with("s/SONG.ini", "x"), CodeCorrupt},
		{"truncated zip", "a.zip", damaged, CodeCorrupt},
		{"not a zip", "a.zip", []byte("<html>"), CodeCorrupt},
		{"not an .sng", "a.sng", []byte("SNGPKG\x00"), CodeCorrupt},
		{"no chart", "a.zip", zipOf("S/song.ini", ini, "T/notes.chart", "n"), CodeNoChart},
		{".sng without notes", "a.sng", sngOf("Fire", "song.opus"), CodeNoChart},
		{"a broken .sng in a zip", "a.zip", with("b.sng", "not one"), CodeCorrupt},
		{"7z by content", "a.zip", []byte("7z\xbc\xaf\x27\x1c rest"), Code7z},
		{"7z by name", "a.7z", with(), Code7z},
		{"rar by content", "a.sng", []byte("Rar!\x1a\x07\x01\x00"), CodeRar},
		{"rar by name", "a.RAR", nil, CodeRar},
		{"rb3con by content", "a", []byte("CON \x00\x00\x00\x00"), CodeRB3Con},
		{"rb3con by name", "song_rb3con", nil, CodeRB3Con},
		{"another file", "a.txt", []byte("hello"), CodeType},
	}
	for _, test := range tests {
		root := t.TempDir()
		songs := filepath.Join(root, "Songs")
		os.Mkdir(songs, 0o755)
		_, err := install(t, songs, test.name, test.data)
		if err == nil || Code(err) != test.code {
			t.Errorf("%s: %v (%s), want %s", test.what, err, Code(err), test.code)
		}
		// Nothing stays, in the library or beside it.
		if entries, _ := os.ReadDir(songs); len(entries) != 0 || len(tree(t, root)) != 0 {
			t.Errorf("%s: left %q", test.what, tree(t, root))
		}
	}
}

func TestLimits(t *testing.T) {
	r, err := zip.NewReader(bytes.NewReader(zipOf("a", "12345")), int64(len(zipOf("a", "12345"))))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteEntry(r.File[0], filepath.Join(t.TempDir(), "a"), 4); Code(err) != CodeTooLarge {
		t.Errorf("over the limit: %v", err)
	}
	many := make([]string, 0, 2*(maxEntries+1))
	for i := range maxEntries + 1 {
		many = append(many, "f"+strings.Repeat("x", i%3)+"/"+string(rune('a'+i%26))+strings.Repeat("y", i/26), "")
	}
	if _, err := install(t, t.TempDir(), "many.zip", zipOf(many...)); Code(err) != CodeTooLarge {
		t.Errorf("too many entries: %v", err)
	}
	if _, err := Receive(context.Background(), strings.NewReader(""), t.TempDir(), MaxFileSize+1, nil); Code(err) != CodeTooLarge {
		t.Errorf("announced too large: %v", err)
	}
}

func TestSweepAndTempNames(t *testing.T) {
	if !strings.HasPrefix(tempPrefix, scanner.TempPrefix) {
		t.Fatalf("scans would list %q", tempPrefix)
	}
	songs := t.TempDir()
	for _, name := range []string{tempPrefix + "old", tempPrefix + "new", "Old Song"} {
		os.Mkdir(filepath.Join(songs, name), 0o755)
	}
	past := time.Now().Add(-48 * time.Hour)
	os.Chtimes(filepath.Join(songs, tempPrefix+"old"), past, past)
	os.Chtimes(filepath.Join(songs, "Old Song"), past, past)
	Sweep(songs)
	var names []string
	entries, _ := os.ReadDir(songs)
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{tempPrefix + "new", "Old Song"}) {
		t.Errorf("left %q", names)
	}
}

func TestFromURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pack.zip":
			w.Write(zipOf("S/song.ini", ini, "S/notes.chart", "n"))
		case "/song.sng":
			w.Write(sngOf("Fire", "notes.chart"))
		default:
			w.Write([]byte("no chart here"))
		}
	}))
	defer srv.Close()
	client := &resolve.Client{Transport: http.DefaultTransport} // the guard is resolve's to test
	songs := t.TempDir()

	var done int64
	path, err := FromURL(context.Background(), client, srv.URL+"/pack.zip", songs, func(n, _ int64) { done = n })
	if err != nil || path != filepath.Join(songs, "S") || done == 0 {
		t.Fatalf("zip: %q %d %v", path, done, err)
	}
	if path, err := FromURL(context.Background(), client, srv.URL+"/song.sng", songs, nil); err != nil || filepath.Base(path) != "Some Band - Fire.sng" {
		t.Fatalf("sng: %q %v", path, err)
	}
	before := tree(t, songs)
	if _, err := FromURL(context.Background(), client, srv.URL+"/bad.zip", songs, nil); Code(err) != CodeCorrupt {
		t.Errorf("not a chart: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FromURL(ctx, client, srv.URL+"/pack.zip", songs, nil); err == nil {
		t.Error("a cancelled download went on")
	}
	if got := tree(t, songs); !slices.Equal(got, before) {
		t.Errorf("failures left %q", got)
	}
}
