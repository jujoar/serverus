package launcher

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"
)

// link writes a Windows shortcut to target, as [MS-SHLLINK] lays it out.
func link(t *testing.T, target string, unicode bool, path ...string) {
	t.Helper()
	le := binary.LittleEndian
	header := make([]byte, 0x4C)
	le.PutUint32(header, 0x4C)
	le.PutUint32(header[20:], 0x1|0x2) // an ID list and where the target is
	ids := []byte{4, 0, 2, 0, 0, 0}

	headerSize := 28
	if unicode {
		headerSize = 36
	}
	base := append([]byte(target), 0)
	if unicode {
		base = []byte("?\x00")
	}
	info := make([]byte, headerSize)
	le.PutUint32(info[4:], uint32(headerSize))
	le.PutUint32(info[8:], 1) // a local path
	le.PutUint32(info[16:], uint32(len(info)))
	info = append(info, base...)
	le.PutUint32(info[24:], uint32(len(info)))
	info = append(info, 0) // nothing follows the base path
	if unicode {
		le.PutUint32(info[28:], uint32(len(info)))
		for _, c := range utf16.Encode([]rune(target)) {
			info = le.AppendUint16(info, c)
		}
		info = append(info, 0, 0)
		le.PutUint32(info[32:], uint32(len(info)))
		info = append(info, 0, 0)
	}
	le.PutUint32(info, uint32(len(info)))
	file(t, string(slices.Concat(header, ids, info)), path...)
}

func TestShortcutTarget(t *testing.T) {
	dir := t.TempDir()
	for name, unicode := range map[string]bool{`C:\Games\Clone Hero\Clone Hero.exe`: false, `D:\ゲーム\Clone Hero.exe`: true} {
		link(t, name, unicode, dir, "a.lnk")
		if got := shortcutTarget(filepath.Join(dir, "a.lnk")); got != name {
			t.Errorf("got %q, want %q", got, name)
		}
	}
	whole, err := os.ReadFile(filepath.Join(dir, "a.lnk"))
	if err != nil {
		t.Fatal(err)
	}
	// Cut short anywhere, or lying about its sizes, it is read without a panic.
	for end := range len(whole) {
		shortcutTarget(file(t, string(whole[:end]), dir, "cut.lnk"))
		broken := slices.Clone(whole)
		broken[end] = 0xFF
		shortcutTarget(file(t, string(broken), dir, "broken.lnk"))
	}
}

func TestCloneHeroOtherPlaces(t *testing.T) {
	roaming, local, user, drive, library, custom := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	env := map[string]string{"APPDATA": roaming, "LOCALAPPDATA": local, "USERPROFILE": user}
	l, _ := fake(t, env)
	l.Drives = func() []string { return []string{drive} }
	songs := Settings{LibraryDirs: []string{filepath.Join(library, "Songs")}}
	found := func(want, what string) {
		t.Helper()
		if got := l.Find(CloneHero, songs); got.Path != want {
			t.Errorf("%s: %+v, want %s", what, got, want)
		}
	}
	// Each is preferred to the ones before it.
	found(file(t, "x", drive, "Clone Hero", "Clone Hero.exe"), "top of a drive")
	found(file(t, "x", drive, "Games", "Clone Hero", "Clone Hero.exe"), "games folder of a drive")
	found(file(t, "x", local, "Clone Hero Launcher", "versions", "1.1", "Clone Hero.exe"), "Clone Hero Launcher")
	target := file(t, "x", custom, "anywhere", "Clone Hero.exe")
	link(t, target, false, roaming, filepath.FromSlash(startMenu), "Clone Hero", "clone hero (portable).LNK")
	found(target, "Start menu shortcut")
	found(file(t, "x", user, "Clone Hero", "Clone Hero.exe"), "home folder")
	found(file(t, "x", library, "Clone Hero.exe"), "next to the songs")

	// A shortcut to something else is no way to start it.
	other := file(t, "x", custom, "cmd.exe")
	link(t, other, false, user, "Desktop", "Clone Hero.lnk")
	if got := l.Find(CloneHero, Settings{}); got.Path == other {
		t.Errorf("a shortcut to another program: %+v", got)
	}
}

func TestInstallDirs(t *testing.T) {
	root := t.TempDir()
	a, b, c := filepath.Join(root, "a"), filepath.Join(root, "b"), filepath.Join(root, "c d.exe files")
	got := InstallDirs(`"`+a+`" `, filepath.Join(b, "Clone Hero.exe")+",0", `"`+filepath.Join(c, "unins000.exe")+`" /SILENT`)
	if want := []string{a, b, c}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	got = InstallDirs("", filepath.Join(a, "icon.ICO"), filepath.Join(a, "uninstall.exe")+" /x")
	if want := []string{a}; !slices.Equal(got, want) {
		t.Errorf("unquoted: %q, want %q", got, want)
	}
	if got := InstallDirs("relative", `MsiExec.exe /X{1234}`, `"unclosed`); got != nil {
		t.Errorf("nothing usable: %q", got)
	}
}

func TestObserve(t *testing.T) {
	dir, songs := t.TempDir(), t.TempDir()
	portable := file(t, "x", dir, "Clone Hero.exe")
	planted := file(t, "x", songs, "Song", "Clone Hero.exe")
	l, _ := fake(t, nil)
	images := map[uint32]string{1: planted, 2: portable}
	var ids []uint32
	l.Processes = func(string) ([]uint32, error) { return ids, nil }
	l.Image = func(id uint32) (string, error) {
		if path, ok := images[id]; ok {
			return path, nil
		}
		return "", os.ErrPermission
	}
	for _, c := range []struct {
		ids     []uint32
		running bool
		path    string
	}{
		{nil, false, ""},
		{[]uint32{9}, true, ""}, // its path cannot be told
		{[]uint32{1}, true, ""}, // never one from the songs folder
		{[]uint32{9, 1, 2}, true, portable},
	} {
		ids = c.ids
		if running, path := l.Observe(CloneHero, []string{songs}); running != c.running || path != c.path {
			t.Errorf("%v: %v %q, want %v %q", c.ids, running, path, c.running, c.path)
		}
	}
	// Remembered, it is found after the game has closed, while it is there.
	got := l.Find(CloneHero, Settings{CloneHeroSeen: portable})
	if got.Path != portable {
		t.Errorf("remembered: %+v", got)
	}
	if err := os.Remove(portable); err != nil {
		t.Fatal(err)
	}
	if got := l.Find(CloneHero, Settings{CloneHeroSeen: portable}); got.Path != "" {
		t.Errorf("gone: %+v", got)
	}
}
