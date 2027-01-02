package visuals

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// pack builds a zip of name and content pairs.
func pack(t *testing.T, pairs ...string) *zip.Reader {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for i := 0; i < len(pairs); i += 2 {
		f, err := w.Create(pairs[i])
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, pairs[i+1])
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		t.Fatal(err)
	}
	return r
}

// songsLibrary makes a folder for each song below a new songs folder.
func songsLibrary(t *testing.T, songs []LibrarySong) string {
	t.Helper()
	root := t.TempDir()
	for _, s := range songs {
		ini := "[song]\nname = " + s.Title + "\nartist = " + s.Artist + "\nkeep = yes\n"
		write(t, filepath.Join(root, filepath.FromSlash(s.Path), "song.ini"), ini)
	}
	return root
}

var owned = []LibrarySong{
	{ID: 1, Path: "Pack/Fire Song", Title: "Fire", Artist: "Band"},
	{ID: 2, Path: "02", Title: "<color=#f00>Water</color>", Artist: "Band"},
	{ID: 3, Path: "03", Title: "Earth", Artist: "Los Otros", Charter: "Ana"},
	{ID: 4, Path: "04", Title: "Wind", Artist: "Band"},
}

func hasVideoIn(root string) func(LibrarySong) bool {
	return func(s LibrarySong) bool { return hasSongVideo(filepath.Join(root, filepath.FromSlash(s.Path))) }
}

func applier(root string) Applier {
	return Applier{
		TempDir: root,
		Folder: func(m Match) (string, error) {
			dir := filepath.Join(root, filepath.FromSlash(m.Path))
			if !isDir(dir) {
				return "", fs.ErrNotExist
			}
			return dir, nil
		},
		Discard: os.Remove,
		Lock:    func() func() { return func() {} },
	}
}

func folderList(t *testing.T, root string) (found []string) {
	t.Helper()
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			rel, _ := filepath.Rel(root, p)
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	return found
}

func TestPlanAndApply(t *testing.T) {
	root := songsLibrary(t, owned)
	write(t, filepath.Join(root, "04", "video.mp4"), "mine")
	zr := pack(t,
		// Exact folder name, ignoring case, with an offset in its song.ini.
		"Set/FIRE SONG/video.mp4", "fire",
		"Set/FIRE SONG/song.ini", "[song]\nname=Whatever\nvideo_start_time = -300\n",
		// By the artist and title of its song.ini.
		"Set/Nameless/video.webm", "water",
		"Set/Nameless/song.ini", "[song]\nname=water\nartist=BAND\n",
		// By "Artist - Title (Charter)".
		"Set/Los Otros - Earth (Ana)/video.mp4", "earth",
		// A song that has a video already.
		"Set/04/video.mp4", "wind",
		// Not owned, and no video.
		"Set/Band - Unowned/video.mp4", "unowned",
		"Set/Band - Fire (Live)/video.mp4", "live",
		"Set/Band - Silent/song.ini", "[song]\n",
		"__MACOSX/Set/FIRE SONG/video.mp4", "junk",
	)
	plan, err := PlanZip(zr, "set.zip", owned, hasVideoIn(root))
	if err != nil {
		t.Fatal(err)
	}
	var matched []int64
	for _, m := range plan.Matches {
		matched = append(matched, m.SongID)
	}
	slices.Sort(matched)
	if !slices.Equal(matched, []int64{1, 2, 3, 4}) {
		t.Fatalf("matched %v", matched)
	}
	if want := []string{"Band - Fire (Live)", "Band - Unowned"}; !slices.Equal(plan.Unmatched, want) {
		t.Errorf("unmatched %v, want %v", plan.Unmatched, want)
	}
	if plan.Bytes(false) != 14 || plan.Bytes(true) != 18 {
		t.Errorf("bytes %d %d", plan.Bytes(false), plan.Bytes(true))
	}
	if _, err := os.Stat(filepath.Join(root, "Pack", "Fire Song", "video.mp4")); err == nil {
		t.Fatal("the preview extracted a file")
	}

	before := folderList(t, root)
	result, err := Apply(context.Background(), zr, plan, false, applier(root))
	if err != nil || result.Added != 3 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("%+v %v", result, err)
	}
	// Nothing is created for what the user does not own.
	if after := folderList(t, root); !slices.Equal(before, after) {
		t.Errorf("folders changed: %v -> %v", before, after)
	}
	for path, want := range map[string]string{
		"Pack/Fire Song/video.mp4": "fire", "02/video.webm": "water", "03/video.mp4": "earth", "04/video.mp4": "mine",
	} {
		if got := read(t, filepath.Join(root, filepath.FromSlash(path))); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
	// Only the offset is taken from the pack's song.ini.
	const ini = "[song]\nname = Fire\nartist = Band\nkeep = yes\nvideo_start_time = -300\n"
	if got := read(t, filepath.Join(root, "Pack", "Fire Song", "song.ini")); got != ini {
		t.Errorf("song.ini: %q", got)
	}

	result, err = Apply(context.Background(), zr, plan, true, applier(root))
	if err != nil || result.Added != 4 || read(t, filepath.Join(root, "04", "video.mp4")) != "wind" {
		t.Errorf("overwrite: %+v %v", result, err)
	}
	if left, _ := filepath.Glob(filepath.Join(root, ".serverus-*")); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func TestApplySongGone(t *testing.T) {
	root := songsLibrary(t, owned[:1])
	zr := pack(t, "Fire Song/video.mp4", "fire")
	plan, err := PlanZip(zr, "set.zip", owned[:1], hasVideoIn(root))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "Pack")); err != nil {
		t.Fatal(err)
	}
	result, err := Apply(context.Background(), zr, plan, false, applier(root))
	if err != nil || result.Failed != 1 || len(folderList(t, root)) != 1 {
		t.Errorf("%+v %v %v", result, err, folderList(t, root))
	}
}

func TestPlanAmbiguousAndRoot(t *testing.T) {
	songs := []LibrarySong{
		{ID: 1, Path: "a/Intro", Title: "Intro", Artist: "One"},
		{ID: 2, Path: "b/Intro", Title: "Intro", Artist: "Two"},
		{ID: 3, Path: "a/Copy", Title: "Twin", Artist: "One"},
		{ID: 4, Path: "b/Copy", Title: "Twin", Artist: "One"},
		{ID: 5, Path: "Solo", Title: "Solo", Artist: "One"},
	}
	none := func(LibrarySong) bool { return false }
	plan, err := PlanZip(pack(t, "Intro/video.mp4", "x", "Copy/video.mp4", "y"), "p.zip", songs, none)
	if err != nil {
		t.Fatal(err)
	}
	// Different songs that cannot be told apart are left; copies of one get it.
	if len(plan.Matches) != 2 || plan.Matches[0].SongID != 3 || !slices.Equal(plan.Unmatched, []string{"Intro"}) {
		t.Errorf("%+v", plan)
	}
	plan, err = PlanZip(pack(t, "video.mp4", "x"), "Solo.zip", songs, none)
	if err != nil || len(plan.Matches) != 1 || plan.Matches[0].SongID != 5 {
		t.Errorf("a video at the root goes by the archive's name: %+v %v", plan, err)
	}
}

func TestPlanRejectsZipSlip(t *testing.T) {
	for _, name := range []string{"../video.mp4", "a/../../video.mp4", "/abs/video.mp4", `..\video.mp4`, `C:\x\video.mp4`} {
		_, err := PlanZip(pack(t, "Fire Song/video.mp4", "ok", name, "x"), "p.zip", owned, func(LibrarySong) bool { return false })
		if !errors.Is(err, ErrZipUnsafe) {
			t.Errorf("%q: got %v, want ErrZipUnsafe", name, err)
		}
	}
	// A colon in a folder name is no drive.
	if _, err := PlanZip(pack(t, "Band - Song: Part 2/video.mp4", strings.Repeat("x", 3)), "p.zip", owned,
		func(LibrarySong) bool { return false }); err != nil {
		t.Error(err)
	}
}
