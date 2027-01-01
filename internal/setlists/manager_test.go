package setlists

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
)

var ctx = context.Background()

type fixture struct {
	t      *testing.T
	store  *db.DB
	m      *Manager
	dir    string
	mirror bool
}

// newFixture never touches a folder of whoever runs the tests.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	f := &fixture{t: t, store: store, dir: filepath.Join(t.TempDir(), FolderName)}
	f.m = NewManager(store, slog.New(slog.NewTextHandler(io.Discard, nil)),
		func() string { return f.dir }, func() string { return "" }, func() bool { return f.mirror })
	return f
}

func songs(hashes ...string) (items []db.SetlistItem) {
	for _, h := range hashes {
		items = append(items, db.SetlistItem{MD5: h, Speed: 100})
	}
	return items
}

func (f *fixture) create(name string, hashes ...string) db.Setlist {
	f.t.Helper()
	s, err := f.store.CreateSetlist(ctx, GameID, name, "node-a", songs(hashes...))
	if err != nil {
		f.t.Fatal(err)
	}
	return s
}

func (f *fixture) apply() Report {
	f.t.Helper()
	report, err := f.m.Apply(ctx)
	if err != nil {
		f.t.Fatal(err)
	}
	return report
}

func (f *fixture) change(id string, change func(*db.Setlist)) {
	f.t.Helper()
	if _, err := f.store.ChangeSetlist(ctx, id, "node-a", func(s *db.Setlist) error {
		change(s)
		return nil
	}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) files() []string {
	f.t.Helper()
	names, err := listFiles(f.dir)
	if err != nil {
		f.t.Fatal(err)
	}
	return names
}

func (f *fixture) read(name string) []Entry {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, name))
	if err != nil {
		f.t.Fatal(err)
	}
	entries, err := Parse(data)
	if err != nil {
		f.t.Fatal(err)
	}
	return entries
}

func (f *fixture) put(name string, data []byte) {
	f.t.Helper()
	if err := os.MkdirAll(f.dir, 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, name), data, 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) backups() (contents [][]byte) {
	f.t.Helper()
	dir := filepath.Join(f.dir, backupDir)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			f.t.Fatal(err)
		}
		contents = append(contents, data)
	}
	return contents
}

func encoded(t *testing.T, hashes ...string) []byte {
	t.Helper()
	var entries []Entry
	for _, h := range hashes {
		entries = append(entries, Entry{h, 100})
	}
	data, err := Encode(entries)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestNoFolderUntilCloneHeroHasOne(t *testing.T) {
	f := newFixture(t)
	f.dir = filepath.Join(t.TempDir(), "no-game", FolderName)
	s := f.create("Rock", hashA)
	report := f.apply()
	if report.Folder != FolderMissing || report.Files[s.ID].State != StatePending {
		t.Fatalf("%+v", report)
	}
	if _, err := os.Stat(filepath.Dir(f.dir)); err == nil {
		t.Error("made a folder where there is no Clone Hero")
	}
}

func TestWritesRenamesAndDeletes(t *testing.T) {
	f := newFixture(t)
	s := f.create("Rock", hashA, hashB)
	report := f.apply()
	if report.Files[s.ID] != (File{"Rock.setlist", StateSynced}) {
		t.Fatalf("%+v", report)
	}
	first, _ := os.ReadFile(filepath.Join(f.dir, "Rock.setlist"))
	if !bytes.Equal(first, encoded(t, hashA, hashB)) {
		t.Fatalf("% x", first)
	}
	f.apply() // nothing changed, so nothing is rewritten
	if n := len(f.backups()); n != 0 {
		t.Errorf("%d backups without a change", n)
	}

	f.change(s.ID, func(s *db.Setlist) { s.Items = songs(hashB) })
	f.apply()
	if got := f.read("Rock.setlist"); len(got) != 1 || got[0].MD5 != hashB {
		t.Errorf("after an edit: %v", got)
	}
	if b := f.backups(); len(b) != 1 || !bytes.Equal(b[0], first) {
		t.Errorf("the file was not backed up before being replaced: %d", len(b))
	}
	if left, _ := filepath.Glob(filepath.Join(f.dir, "*.tmp")); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}

	f.change(s.ID, func(s *db.Setlist) { s.Name = "Metal" })
	f.apply()
	if got := f.files(); !slices.Equal(got, []string{"Metal.setlist"}) {
		t.Errorf("after renaming: %v", got)
	}
	f.change(s.ID, func(s *db.Setlist) { s.Name = "METAL" })
	f.apply()
	if got := f.files(); !slices.Equal(got, []string{"METAL.setlist"}) {
		t.Errorf("after changing the case: %v", got)
	}

	if err := f.store.DeleteSetlist(ctx, s.ID, "node-a"); err != nil {
		t.Fatal(err)
	}
	f.apply()
	if got := f.files(); len(got) != 0 {
		t.Errorf("after deleting: %v", got)
	}
	if !slices.ContainsFunc(f.backups(), func(b []byte) bool { return bytes.Equal(b, encoded(t, hashB)) }) {
		t.Error("the deleted setlist was not kept among the backups")
	}
}

func TestOldBackupsAreDropped(t *testing.T) {
	f := newFixture(t)
	s := f.create("Rock", hashA)
	f.apply()
	for range keptBackups + 4 {
		f.change(s.ID, func(s *db.Setlist) { s.Items = append(s.Items, songs(hashB)...) })
		f.apply()
	}
	if n := len(f.backups()); n != keptBackups {
		t.Errorf("%d backups, want %d", n, keptBackups)
	}
}

func TestNamesStayInsideTheFolderAndApart(t *testing.T) {
	f := newFixture(t)
	f.create(`..\..\escape`, hashA)
	a := f.create("Same", hashA)
	b := f.create("same", hashB)
	f.apply()
	files := f.files()
	if len(files) != 3 || !slices.Contains(files, "_.._escape.setlist") {
		t.Fatalf("%v", files)
	}
	report := f.apply()
	names := []string{strings.ToLower(report.Files[a.ID].Name), strings.ToLower(report.Files[b.ID].Name)}
	slices.Sort(names)
	if !slices.Equal(names, []string{"same (2).setlist", "same.setlist"}) {
		t.Errorf("two of one name: %v", names)
	}
	if entries, _ := os.ReadDir(filepath.Dir(f.dir)); len(entries) != 1 {
		t.Errorf("written outside the folder: %v", entries)
	}
}

func TestOtherFilesAreNeverOverwritten(t *testing.T) {
	f := newFixture(t)
	unknown := []byte("\xEA\xEC\x33\x02 a later version")
	mine := encoded(t, hashB)
	f.put("Rock.setlist", unknown)
	f.put("Pop.setlist", mine)
	rock, pop := f.create("Rock", hashA), f.create("Pop", hashA)
	report := f.apply()
	if report.Files[rock.ID].Name != "Rock (2).setlist" || report.Files[pop.ID].Name != "Pop (2).setlist" {
		t.Fatalf("%+v", report.Files)
	}
	for name, want := range map[string][]byte{"Rock.setlist": unknown, "Pop.setlist": mine} {
		if got, _ := os.ReadFile(filepath.Join(f.dir, name)); !bytes.Equal(got, want) {
			t.Errorf("%s was changed", name)
		}
	}

	// A managed file that turns into something else stays too.
	f.put("Rock (2).setlist", unknown)
	f.change(rock.ID, func(s *db.Setlist) { s.Items = songs(hashB) })
	if state := f.apply().Files[rock.ID].State; state != StateUnreadable {
		t.Errorf("state %q", state)
	}
	if err := f.m.Resolve(ctx, rock.ID, "overwrite", CloneHero, "node-a", nil); !errors.Is(err, ErrHeader) {
		t.Errorf("overwrite: %v", err)
	}
	if err := f.store.DeleteSetlist(ctx, rock.ID, "node-a"); err != nil {
		t.Fatal(err)
	}
	f.apply()
	if got, _ := os.ReadFile(filepath.Join(f.dir, "Rock (2).setlist")); !bytes.Equal(got, unknown) {
		t.Error("deleting removed a file that is not a setlist")
	}
}

func TestAnIdenticalFileIsAdopted(t *testing.T) {
	f := newFixture(t)
	f.put("Rock.setlist", encoded(t, hashA))
	s := f.create("Rock", hashA)
	if got := f.apply().Files[s.ID]; got != (File{"Rock.setlist", StateSynced}) {
		t.Errorf("%+v", got)
	}
}

func TestChangedInTheGame(t *testing.T) {
	f := newFixture(t)
	s := f.create("Rock", hashA)
	f.apply()
	game := encoded(t, hashA, hashB) // the game adds a song
	f.put("Rock.setlist", game)

	if state := f.apply().Files[s.ID].State; state != StateChanged {
		t.Fatalf("state %q", state)
	}
	f.change(s.ID, func(s *db.Setlist) { s.Name = "Rock" })
	f.apply()
	if got, _ := os.ReadFile(filepath.Join(f.dir, "Rock.setlist")); !bytes.Equal(got, game) {
		t.Fatal("the game's change was overwritten")
	}

	// The server's Namer reads the library from the same database.
	names := func(context.Context, []string) (map[string]Chart, bool) {
		wait, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if _, err := f.store.ListSetlists(wait, false); err != nil {
			t.Errorf("the store cannot be read while names are looked up: %v", err)
		}
		return map[string]Chart{hashB: {MD5: hashB, Title: "Song B", Artist: "Band"}}, true
	}
	if err := f.m.Resolve(ctx, s.ID, "import", CloneHero, "node-a", names); err != nil {
		t.Fatal(err)
	}
	got, _ := f.store.GetSetlist(ctx, s.ID)
	if len(got.Items) != 2 || got.Items[1].Title != "Song B" {
		t.Errorf("imported %+v", got.Items)
	}
	if state := f.apply().Files[s.ID].State; state != StateSynced {
		t.Errorf("after import: %q", state)
	}

	f.put("Rock.setlist", encoded(t))
	if err := f.m.Resolve(ctx, s.ID, "overwrite", CloneHero, "node-a", nil); err != nil {
		t.Fatal(err)
	}
	if got := f.read("Rock.setlist"); len(got) != 2 {
		t.Errorf("after overwrite: %v", got)
	}
	if !slices.ContainsFunc(f.backups(), func(b []byte) bool { return bytes.Equal(b, encoded(t)) }) {
		t.Error("the overwritten file was not backed up")
	}
}

func TestMirrorTakesAChangeOfTheSetlist(t *testing.T) {
	f := newFixture(t)
	f.mirror = true
	s := f.create("Rock", hashA)
	f.apply()
	f.put("Rock.setlist", encoded(t, hashB))
	if state := f.apply().Files[s.ID].State; state != StateChanged {
		t.Fatalf("an unchanged setlist: %q", state)
	}
	f.change(s.ID, func(s *db.Setlist) { s.Items = songs(hashA, hashB) })
	if state := f.apply().Files[s.ID].State; state != StateSynced || len(f.read("Rock.setlist")) != 2 {
		t.Errorf("a changed setlist: %q", state)
	}
	if !slices.ContainsFunc(f.backups(), func(b []byte) bool { return bytes.Equal(b, encoded(t, hashB)) }) {
		t.Error("the mirror's own file was not backed up")
	}
}

func TestAFileRemovedByHandComesBack(t *testing.T) {
	f := newFixture(t)
	f.create("Rock", hashA)
	f.apply()
	if err := os.Remove(filepath.Join(f.dir, "Rock.setlist")); err != nil {
		t.Fatal(err)
	}
	f.apply()
	if got := f.files(); !slices.Equal(got, []string{"Rock.setlist"}) {
		t.Errorf("%v", got)
	}
}

func TestImport(t *testing.T) {
	f := newFixture(t)
	mine := encoded(t, hashB, hashA)
	f.put("Mine.setlist", mine)
	f.put("Broken.setlist", []byte("nope"))
	f.put("notes.txt", []byte("not a setlist"))

	files, err := f.m.Unmanaged(ctx, CloneHero)
	if err != nil || len(files) != 2 || files[0].Valid || !files[1].Valid || files[1].Songs != 2 {
		t.Fatalf("%+v %v", files, err)
	}
	done, err := f.m.Import(ctx, "node-a", func(context.Context, []string) (map[string]Chart, bool) {
		return map[string]Chart{hashA: {MD5: hashA, Title: "A", Artist: "Band"}}, true
	}, ImportOptions{})
	if err != nil || done.Imported != 1 || !slices.Equal(done.Skipped, []string{"Broken.setlist"}) {
		t.Fatalf("%+v %v", done, err)
	}
	lists, _ := f.store.ListSetlists(ctx, false)
	if len(lists) != 1 || lists[0].Name != "Mine" || len(lists[0].Items) != 2 || lists[0].Items[0].MD5 != hashB ||
		lists[0].Items[1].Title != "A" {
		t.Fatalf("%+v", lists)
	}
	if got, _ := os.ReadFile(filepath.Join(f.dir, "Mine.setlist")); !bytes.Equal(got, mine) || len(f.backups()) != 0 {
		t.Error("importing changed the file")
	}
	if again, err := f.m.Import(ctx, "node-a", nil, ImportOptions{}); err != nil || again.Imported != 0 {
		t.Errorf("imported twice: %+v %v", again, err)
	}
}

func TestCheckDir(t *testing.T) {
	good := filepath.Join(t.TempDir(), "setlists")
	if err := os.Mkdir(good, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		good:                                  "",
		FolderName:                            "setlists_path_relative",
		`\\server\share\Setlists`:             "setlists_path_network",
		filepath.Dir(good):                    "setlists_path_name",
		filepath.Join(good, "no", FolderName): "setlists_path_missing",
	} {
		if got := CheckDir(path); got != want {
			t.Errorf("CheckDir(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestDefaultDirFollowsOneDrive(t *testing.T) {
	home := t.TempDir()
	want := filepath.Join(home, "Documents", "Clone Hero", FolderName)
	if got := defaultDirIn(home); got != want {
		t.Errorf("without Clone Hero: %s", got)
	}
	cloud := filepath.Join(home, "OneDrive", "Documents", "Clone Hero")
	if err := os.MkdirAll(cloud, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := defaultDirIn(home); got != filepath.Join(cloud, FolderName) {
		t.Errorf("with it in OneDrive only: %s", got)
	}
}
