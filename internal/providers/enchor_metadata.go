package providers

import (
	"cmp"
	"encoding/hex"
	"math"
	"slices"
	"time"

	"serverus/internal/downloader/resolve"
	"serverus/internal/sngmeta"
)

// enchorSong is the part of one /search result that Serverus shows. Pointers
// keep a missing or null field apart from false and zero.
type enchorSong struct {
	MD5         string   `json:"md5"`
	Name        string   `json:"name"`
	Artist      string   `json:"artist"`
	Album       string   `json:"album"`
	Genre       string   `json:"genre"`
	Year        string   `json:"year"`
	Charter     string   `json:"charter"`
	AlbumArtMD5 string   `json:"albumArtMd5"`
	SongLength  int      `json:"song_length"`  // ms
	Delay       *float64 `json:"delay"`        // song.ini, ms
	ChartOffset *float64 `json:"chart_offset"` // .chart Offset, seconds
	HasVideo    *bool    `json:"hasVideoBackground"`
	PreviewMS   *int     `json:"preview_start_time"` // -1 means unset
	Modified    string   `json:"modifiedTime"`       // RFC 3339
	enchorTiers
	NotesData struct {
		NoteCounts      []noteCount `json:"noteCounts"`
		MaxNPS          []peakNPS   `json:"maxNps"`
		EffectiveLength float64     `json:"effectiveLength"` // ms, first note to last
		DrumType        *int        `json:"drumType"`
		HasVocals       *bool       `json:"hasVocals"`
		HasSoloSections *bool       `json:"hasSoloSections"`
		HasLyrics       *bool       `json:"hasLyrics"`
		HasForcedNotes  *bool       `json:"hasForcedNotes"`
		HasTapNotes     *bool       `json:"hasTapNotes"`
		HasOpenNotes    *bool       `json:"hasOpenNotes"`
	} `json:"notesData"`
}

// enchorTiers are the intensity ratings; -1 means not rated.
type enchorTiers struct {
	Guitar        *int `json:"diff_guitar"`
	GuitarCoop    *int `json:"diff_guitar_coop"`
	Rhythm        *int `json:"diff_rhythm"`
	Bass          *int `json:"diff_bass"`
	Drums         *int `json:"diff_drums"`
	DrumsReal     *int `json:"diff_drums_real"`
	Keys          *int `json:"diff_keys"`
	GuitarGHL     *int `json:"diff_guitarghl"`
	GuitarCoopGHL *int `json:"diff_guitar_coop_ghl"`
	RhythmGHL     *int `json:"diff_rhythm_ghl"`
	BassGHL       *int `json:"diff_bassghl"`
	Vocals        *int `json:"diff_vocals"`
}

// noteCount is one charted difficulty in enchor's metadata.
type noteCount struct {
	Instrument string `json:"instrument"`
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
}

// peakNPS is the busiest second of one charted difficulty.
type peakNPS struct {
	Instrument string   `json:"instrument"`
	Difficulty string   `json:"difficulty"`
	NPS        *float64 `json:"nps"`
}

// The order instruments and difficulties are listed in; unknown ones go last.
var (
	instrumentOrder = []string{"guitar", "guitarcoop", "rhythm", "bass", "drums", "keys",
		"guitarghl", "guitarcoopghl", "rhythmghl", "bassghl", "vocals"}
	difficultyOrder = []string{"expert", "hard", "medium", "easy"}
)

func (e *EnchorProvider) result(s enchorSong) SearchResult {
	n := s.NotesData
	link := resolve.Classify(e.fileURL(s.MD5))
	return SearchResult{
		DirectDownload: link.Direct, DownloadHost: link.Host,
		ProviderID: e.ProviderID(), ProviderSongID: s.MD5,
		Title: sngmeta.StripTags(s.Name), Artist: sngmeta.StripTags(s.Artist), Album: sngmeta.StripTags(s.Album),
		Genre: sngmeta.StripTags(s.Genre), Year: s.Year, Charter: sngmeta.StripTags(s.Charter),
		AlbumArtURL: e.albumArtURL(s.AlbumArtMD5),
		DurationMS:  max(s.SongLength, 0), OffsetMS: offsetMS(s.Delay, s.ChartOffset),
		PreviewStartMS: previewStartMS(s.PreviewMS), ModifiedAt: modifiedAt(s.Modified),
		Instruments: instruments(s),
		Features: Features{
			SoloSections: n.HasSoloSections, Lyrics: n.HasLyrics, ForcedNotes: n.HasForcedNotes,
			TapNotes: n.HasTapNotes, OpenNotes: n.HasOpenNotes, VideoBackground: s.HasVideo,
		},
		MissingDifficulties: missingDifficulties(n.NoteCounts),
	}
}

func (e *EnchorProvider) albumArtURL(md5 string) string {
	if raw, err := hex.DecodeString(md5); err != nil || len(raw) != 16 {
		return ""
	}
	return e.FilesBaseURL + "/" + md5 + ".jpg"
}

func previewStartMS(ms *int) int {
	if ms == nil {
		return 0
	}
	return max(*ms, 0)
}

// modifiedAt drops a date that no client could read.
func modifiedAt(value string) string {
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		return ""
	}
	return value
}

// offsetMS is the chart's audio offset; a song.ini delay replaces the .chart one.
func offsetMS(delay, chartOffset *float64) int {
	if delay != nil && *delay != 0 {
		return int(math.Round(*delay))
	}
	if chartOffset != nil {
		return int(math.Round(*chartOffset * 1000))
	}
	return 0
}

// instruments groups the charted difficulties by instrument, adding vocals,
// which enchor reports only as a flag.
func instruments(s enchorSong) []Instrument {
	n := s.NotesData
	tracks := map[string][]Track{}
	for _, c := range n.NoteCounts {
		if c.Count <= 0 {
			continue
		}
		t := Track{Difficulty: c.Difficulty, Notes: c.Count}
		// enchor.us derives its average the same way; it does not send one.
		if c.Count >= 2 && n.EffectiveLength > 0 {
			avg := math.Round(float64(c.Count)/(n.EffectiveLength/1000)*100) / 100
			t.AvgNPS = &avg
		}
		for _, p := range n.MaxNPS {
			if p.Instrument == c.Instrument && p.Difficulty == c.Difficulty && p.NPS != nil && *p.NPS > 0 {
				t.MaxNPS = p.NPS
			}
		}
		tracks[c.Instrument] = append(tracks[c.Instrument], t)
	}
	if n.HasVocals != nil && *n.HasVocals {
		tracks["vocals"] = nil // listed, with no difficulties
	}

	var list []Instrument
	for name, t := range tracks {
		slices.SortFunc(t, func(a, b Track) int {
			return cmp.Compare(rank(difficultyOrder, a.Difficulty), rank(difficultyOrder, b.Difficulty))
		})
		in := Instrument{Name: name, Intensity: s.tier(name), Tracks: t}
		if name == "drums" && n.DrumType != nil {
			switch *n.DrumType {
			case 1:
				in.Drums = "pro"
				if in.Intensity == nil {
					in.Intensity = rated(s.DrumsReal)
				}
			case 2:
				in.Drums = "five_lane"
			}
		}
		list = append(list, in)
	}
	slices.SortFunc(list, func(a, b Instrument) int {
		return cmp.Or(cmp.Compare(rank(instrumentOrder, a.Name), rank(instrumentOrder, b.Name)),
			cmp.Compare(a.Name, b.Name))
	})
	return list
}

func rank(order []string, name string) int {
	if i := slices.Index(order, name); i >= 0 {
		return i
	}
	return len(order)
}

func (t enchorTiers) tier(instrument string) *int {
	return rated(map[string]*int{
		"guitar": t.Guitar, "guitarcoop": t.GuitarCoop, "rhythm": t.Rhythm, "bass": t.Bass,
		"drums": t.Drums, "keys": t.Keys, "vocals": t.Vocals, "guitarghl": t.GuitarGHL,
		"guitarcoopghl": t.GuitarCoopGHL, "rhythmghl": t.RhythmGHL, "bassghl": t.BassGHL,
	}[instrument])
}

// rated drops the -1 that stands for "no rating".
func rated(tier *int) *int {
	if tier == nil || *tier < 0 {
		return nil
	}
	return tier
}
