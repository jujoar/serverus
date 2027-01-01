package setlists

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"testing"
)

const (
	hashA = "0123456789abcdef0123456789abcdef"
	hashB = "fedcba9876543210fedcba9876543210"
)

// file builds a setlist by hand, so that the tests do not rest on Encode.
func file(entries ...string) []byte {
	data := []byte{0xEA, 0xEC, 0x33, 0x01, byte(len(entries)), 0, 0, 0}
	for _, e := range entries {
		data = append(data, e...)
	}
	return data
}

func TestEncodeLayout(t *testing.T) {
	got, err := Encode([]Entry{{MD5: hashA, Speed: 100}, {MD5: hashB, Speed: 300}})
	if err != nil {
		t.Fatal(err)
	}
	want := file(
		"\x20"+strings.ToUpper(hashA)+"\x64\x00",
		"\x20"+strings.ToUpper(hashB)+"\x2c\x01", // 300 = 0x012C: both bytes are used
	)
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x\nwant % x", got, want)
	}
	if len(got) != 8+2*35 {
		t.Errorf("%d bytes: each song must take 35", len(got))
	}
	if binary.LittleEndian.Uint32(got) != 20180202 {
		t.Errorf("header % x", got[:4])
	}
}

func TestRoundTrip(t *testing.T) {
	entries := []Entry{{hashA, MinSpeed}, {hashB, 255}, {hashA, 256}, {hashB, 300}, {hashA, MaxSpeed}}
	data, err := Encode(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(data)
	if err != nil || !slices.Equal(got, entries) {
		t.Fatalf("got %v, %v", got, err)
	}
	empty, err := Encode(nil)
	if err != nil || len(empty) != 8 {
		t.Fatalf("empty setlist: % x, %v", empty, err)
	}
	if got, err := Parse(empty); err != nil || len(got) != 0 {
		t.Errorf("empty setlist: %v, %v", got, err)
	}
}

func TestSpeedIsKeptInRange(t *testing.T) {
	data, err := Encode([]Entry{{hashA, 0}, {hashA, 1}, {hashA, 70000}, {hashA, -5}})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := Parse(data)
	for i, want := range []int{NormalSpeed, MinSpeed, MaxSpeed, MinSpeed} {
		if got[i].Speed != want {
			t.Errorf("song %d: speed %d, want %d", i, got[i].Speed, want)
		}
	}
	odd := file("\x20" + hashA + "\xff\xff")
	if got, err := Parse(odd); err != nil || got[0].Speed != MaxSpeed {
		t.Errorf("speed 65535 read as %v, %v", got, err)
	}
}

func TestParseRefuses(t *testing.T) {
	good := file("\x20" + strings.ToUpper(hashA) + "\x64\x00")
	huge := []byte{0xEA, 0xEC, 0x33, 0x01, 0xff, 0xff, 0xff, 0xff}
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"empty":            {nil, ErrHeader},
		"other magic":      {append([]byte{0xEA, 0xEC, 0x33, 0x02}, good[4:]...), ErrHeader},
		"a text file":      {[]byte("[song]\nname=x\n"), ErrHeader},
		"no count":         {good[:6], ErrTruncated},
		"cut entry":        {good[:len(good)-1], ErrTruncated},
		"count too high":   {file()[:8:8], nil},
		"trailing byte":    {append(slices.Clone(good), 0), ErrOversized},
		"absurd count":     {huge, ErrOversized},
		"wrong length":     {file("\x1f" + hashA + "\x64\x00"), ErrEntry},
		"not hex":          {file("\x20" + strings.Repeat("z", 32) + "\x64\x00"), ErrEntry},
		"count, no songs":  {[]byte{0xEA, 0xEC, 0x33, 0x01, 1, 0, 0, 0}, ErrTruncated},
		"beyond the limit": {make([]byte, 0), ErrHeader},
	} {
		if _, err := Parse(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if _, err := Encode([]Entry{{MD5: "abc"}}); !errors.Is(err, ErrEntry) {
		t.Errorf("a short hash was written: %v", err)
	}
	if _, err := Encode(make([]Entry, MaxEntries+1)); !errors.Is(err, ErrOversized) {
		t.Errorf("too many songs: %v", err)
	}
}

func TestFileName(t *testing.T) {
	for name, want := range map[string]string{
		"Favorites":              "Favorites.setlist",
		`..\..\Windows\evil`:     "_.._Windows_evil.setlist",
		"../../etc/passwd":       "_.._etc_passwd.setlist",
		`C:\boot`:                "C__boot.setlist",
		`a<b>c:d"e/f\g|h?i*j`:    "a_b_c_d_e_f_g_h_i_j.setlist",
		"CON":                    "_CON.setlist",
		"nul.backup":             "_nul.backup.setlist",
		"com1":                   "_com1.setlist",
		"LPT9 .x":                "_LPT9 .x.setlist",
		"Comets":                 "Comets.setlist",
		"...":                    "Setlist.setlist",
		" trailing. . ":          "trailing.setlist",
		"tab\there":              "tab_here.setlist",
		"ハードロック":                 "ハードロック.setlist",
		strings.Repeat("é", 200): strings.Repeat("é", maxStemBytes/2) + ".setlist",
	} {
		if got := FileName(name, 1); got != want {
			t.Errorf("FileName(%q) = %q, want %q", name, got, want)
		}
	}
	if got := FileName("Rock", 3); got != "Rock (3).setlist" {
		t.Errorf("third of a name: %q", got)
	}
	for _, name := range []string{"", "   ", "a\nb", strings.Repeat("x", MaxNameRunes+1), "\xff"} {
		if _, ok := CleanName(name); ok {
			t.Errorf("CleanName accepts %q", name)
		}
	}
}
