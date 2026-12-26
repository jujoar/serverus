package sngmeta

import (
	"bytes"
	"encoding/binary"
	"maps"
	"testing"
)

func build(pairs ...string) []byte {
	b := append([]byte("SNGPKG"), make([]byte, 4+16+8)...)
	b = binary.LittleEndian.AppendUint64(b, uint64(len(pairs)/2))
	for _, s := range pairs {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(s)))
		b = append(b, s...)
	}
	return b
}

func TestRead(t *testing.T) {
	got, err := Read(bytes.NewReader(build("name", "Song", "artist", "Band")))
	want := map[string]string{"name": "Song", "artist": "Band"}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}

	valid := build("name", "Song")
	for name, data := range map[string][]byte{
		"empty":     nil,
		"magic":     append([]byte("NOTSNG"), valid[6:]...),
		"truncated": valid[:len(valid)-1],
	} {
		if _, err := Read(bytes.NewReader(data)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestStripTags(t *testing.T) {
	if got := StripTags("<color=#ff0000><b>Ana</B></color> <3"); got != "Ana <3" {
		t.Errorf("got %q", got)
	}
}
