package sng_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"serverus/internal/sng"
	"serverus/internal/sng/sngtest"
)

func pattern(n int, seed byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7) + seed
	}
	return b
}

func TestOpenReadsFiles(t *testing.T) {
	a, b := pattern(700, 1), pattern(33, 9)
	data := sngtest.Build([]string{"name", "x"}, sngtest.File{Name: "song.opus", Data: a}, sngtest.File{Name: "album.png", Data: b})
	r := bytes.NewReader(data)
	pkg, err := sng.Open(r, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Entries) != 2 || pkg.Entries[0].Name != "song.opus" || pkg.DataLen != 733 {
		t.Fatalf("package %+v", pkg)
	}
	for i, want := range [][]byte{a, b} {
		f := pkg.File(r, pkg.Entries[i])
		if got, err := io.ReadAll(f); err != nil || !bytes.Equal(got, want) {
			t.Errorf("file %d: %v", i, err)
		}
		// From the middle, at an offset the mask does not repeat on.
		part := make([]byte, 20)
		if _, err := f.ReadAt(part, 13); (err != nil && err != io.EOF) || !bytes.Equal(part, want[13:33]) {
			t.Errorf("file %d from 13: %v", i, err)
		}
	}
}

func TestOpenRejects(t *testing.T) {
	good := sngtest.Build(nil, sngtest.File{Name: "song.opus", Data: pattern(64, 0)})
	version := bytes.Clone(good)
	version[6] = 2
	for name, data := range map[string][]byte{
		"empty":        nil,
		"not a .sng":   []byte("PK\x03\x04 something else entirely, long enough"),
		"cut header":   good[:30],
		"cut data":     good[:len(good)-1],
		"newer format": version,
	} {
		if _, err := sng.Open(bytes.NewReader(data), int64(len(data))); err == nil {
			t.Errorf("%s: accepted", name)
		} else if (name == "newer format") != errors.Is(err, sng.ErrUnsupported) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
