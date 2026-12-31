package songini

import (
	"os"
	"path/filepath"
	"testing"
)

const sample = "\ufeff; made by hand\r\n[Song]\r\nName = Old\r\nartist=Band\r\ndiff_guitar =  4\r\n" +
	"pro_drums = True\r\n\r\n; video\r\nvideo_start_time = -2000\r\nmy_key = a = b\r\n"

func TestSetPreservesEverythingElse(t *testing.T) {
	f := Parse([]byte(sample))
	if string(f.Bytes()) != sample {
		t.Fatalf("unchanged file differs: %q", f.Bytes())
	}
	f.Set("name", "New")
	f.Set("album", "First") // missing: added to [song]
	want := "\ufeff; made by hand\r\n[Song]\r\nName = New\r\nartist=Band\r\ndiff_guitar =  4\r\n" +
		"pro_drums = True\r\n\r\n; video\r\nvideo_start_time = -2000\r\nmy_key = a = b\r\nalbum = First\r\n"
	if got := string(f.Bytes()); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if v := f.Values(); v["name"] != "New" || v["my_key"] != "a = b" || v["diff_guitar"] != "4" {
		t.Fatalf("values %v", v)
	}
}

func TestSetCases(t *testing.T) {
	for name, c := range map[string]struct{ in, key, value, want string }{
		"every line of a repeated key": {"[song]\nyear=1\nYear = 2\n", "year", "3", "[song]\nyear=3\nYear = 3\n"},
		"empty removes":                {"[song]\nalbum = X\ngenre = Y\n", "album", "", "[song]\ngenre = Y\n"},
		"empty and missing":            {"[song]\n", "album", "", "[song]\n"},
		"before the next section":      {"[song]\na=1\n\n[other]\nb=2\n", "delay", "5", "[song]\na=1\ndelay = 5\n\n[other]\nb=2\n"},
		"no final newline":             {"[song]\na=1", "delay", "5", "[song]\na=1\ndelay = 5\n"},
		"no section":                   {"a=1\n\n", "delay", "5", "a=1\ndelay = 5\n\n"},
		"empty file":                   {"", "name", "N", "name = N\r\n"},
		"comment is not a setting":     {"[song]\n;name=x\n", "name", "N", "[song]\n;name=x\nname = N\n"},
		"other bytes are kept":         {"[song]\nartist = Mot\xf6rhead\nname=a\n", "name", "b", "[song]\nartist = Mot\xf6rhead\nname=b\n"},
	} {
		f := Parse([]byte(c.in))
		f.Set(c.key, c.value)
		if got := string(f.Bytes()); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestUTF16KeepsItsEncoding(t *testing.T) {
	// "[song]\nname=é\n" in UTF-16, both orders.
	for _, data := range [][]byte{
		{0xff, 0xfe, '[', 0, 's', 0, 'o', 0, 'n', 0, 'g', 0, ']', 0, '\n', 0, 'n', 0, 'a', 0, 'm', 0, 'e', 0, '=', 0, 0xe9, 0, '\n', 0},
		{0xfe, 0xff, 0, '[', 0, 's', 0, 'o', 0, 'n', 0, 'g', 0, ']', 0, '\n', 0, 'n', 0, 'a', 0, 'm', 0, 'e', 0, '=', 0, 0xe9, 0, '\n'},
	} {
		f := Parse(data)
		if got := f.Values()["name"]; got != "é" {
			t.Fatalf("name %q", got)
		}
		if string(f.Bytes()) != string(data) {
			t.Fatalf("round trip differs: %v", f.Bytes())
		}
		f.Set("name", "ü")
		again := Parse(f.Bytes())
		if again.Values()["name"] != "ü" || f.Bytes()[0] != data[0] {
			t.Fatalf("after edit %v", f.Bytes())
		}
		if Decode(data) != "[song]\nname=é\n" {
			t.Fatalf("decoded %q", Decode(data))
		}
	}
}

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "song.ini")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, ".serverus-", []byte("new")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	left, _ := os.ReadDir(dir)
	if err != nil || string(data) != "new" || len(left) != 1 {
		t.Fatalf("%q, %v, %d entries", data, err, len(left))
	}
	if err := WriteFile(filepath.Join(dir, "missing", "song.ini"), ".serverus-", nil); err == nil {
		t.Fatal("want an error without the folder")
	}
}
