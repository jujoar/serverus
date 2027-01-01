package scores_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"serverus/internal/scores"
	"serverus/internal/scores/scorestest"
)

const (
	md5A = "00112233445566778899aabbccddeeff"
	md5B = "ffeeddccbbaa99887766554433221100"
)

func fixture() []byte {
	return scorestest.Build(
		scorestest.Song{MD5: md5A, Plays: 300, Entries: []scorestest.Entry{
			{Instrument: 0, Difficulty: 3, Percent: 100, FullCombo: 1, Speed: 100, Stars: 7, Modifiers: 1, Points: 250_000},
			{Instrument: 1, Difficulty: 2, Percent: 87, Speed: 150, Stars: 4, Modifiers: 1, Points: 90_000},
		}},
		scorestest.Song{MD5: md5B, Plays: 1, Entries: []scorestest.Entry{
			{Instrument: 9, Difficulty: 0, Percent: 55, Speed: 75, Stars: 2, Points: 1200},
			{Instrument: 42, Difficulty: 1, Percent: 1, Speed: 100, Points: 5},
		}},
	)
}

func TestParse(t *testing.T) {
	file, err := scores.Parse(fixture())
	if err != nil || len(file) != 2 {
		t.Fatalf("%d songs, %v", len(file), err)
	}
	want := []scores.Score{
		{Instrument: "guitar", Difficulty: "expert", Percent: 100, FullCombo: true, Speed: 100, Stars: 7, Score: 250_000},
		{Instrument: "bass", InstrumentID: 1, Difficulty: "hard", Percent: 87, Speed: 150, Stars: 4, Score: 90_000},
	}
	if a := file[md5A]; a.Plays != 300 || !slices.Equal(a.Scores, want) {
		t.Errorf("first song: %+v", a)
	}
	b := file[md5B]
	if len(b.Scores) != 2 || b.Scores[0].Instrument != "drumsPro" || b.Scores[0].Difficulty != "easy" ||
		b.Scores[1].Instrument != "other" || b.Scores[1].InstrumentID != 42 {
		t.Errorf("second song: %+v", b)
	}
}

// The layout's header bytes, as every other reader of the format spells them.
func TestVersionBytes(t *testing.T) {
	if got := scorestest.Build()[:4]; !bytes.Equal(got, []byte{0x41, 0x65, 0x34, 0x01}) {
		t.Errorf("header % x", got)
	}
}

// Clone Hero does not truncate the file it rewrites.
func TestParseIgnoresStaleBytes(t *testing.T) {
	file, err := scores.Parse(append(fixture(), bytes.Repeat([]byte{0xAB}, 61)...))
	if err != nil || len(file) != 2 {
		t.Errorf("%d songs, %v", len(file), err)
	}
}

func TestParseRejects(t *testing.T) {
	whole := fixture()
	huge := slices.Clone(whole)
	copy(huge[4:8], []byte{0xff, 0xff, 0xff, 0xff})
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"empty":              {nil, scores.ErrNotScoreData},
		"short header":       {whole[:7], scores.ErrNotScoreData},
		"other file":         {[]byte("this is not a score file"), scores.ErrNotScoreData},
		"later version":      {scorestest.BuildVersion(20251011), scores.ErrVersion},
		"cut in a song":      {whole[:12], scores.ErrTruncated},
		"cut in an entry":    {whole[:len(whole)-1], scores.ErrTruncated},
		"cut after a record": {whole[:8+20+32], scores.ErrTruncated},
		"huge count":         {huge, scores.ErrTruncated},
	} {
		if _, err := scores.Parse(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

// Every prefix of a file must be refused or read, never panic.
func TestParseEveryPrefix(t *testing.T) {
	whole := fixture()
	for i := range len(whole) {
		if _, err := scores.Parse(whole[:i]); err == nil {
			t.Errorf("accepted %d of %d bytes", i, len(whole))
		}
	}
}

func TestParseSkipsBadEntries(t *testing.T) {
	file, err := scores.Parse(scorestest.Build(scorestest.Song{MD5: md5A, Entries: []scorestest.Entry{
		{Difficulty: 4}, {Percent: 101}, {FullCombo: 2}, {Stars: 8}, {Points: 1 << 31}, {Percent: 10, Speed: 100},
	}}))
	if err != nil || len(file[md5A].Scores) != 1 || file[md5A].Scores[0].Percent != 10 {
		t.Errorf("%+v, %v", file, err)
	}
}
