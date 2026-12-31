package providers

import (
	"cmp"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"serverus/internal/downloader/resolve"
	"serverus/internal/sngmeta"
)

// Formats of other games are left out of the results altogether. Rock Band ones,
// whose names start with "rb", and "rv" are listed, to be handled by hand.
func rvListed(format string) bool {
	return rvPlayable(format) || format == "rv" || strings.HasPrefix(format, "rb")
}

// rvPlayable are the formats Clone Hero reads: its own and Phase Shift's.
func rvPlayable(format string) bool { return format == "ch" || format == "ps" }

// absolute resolves what RhythmVerse gives as a full URL or as a path on its own
// site; "" for anything that is not a plain web link.
func (p *RhythmVerseProvider) absolute(raw string) string {
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		base, err := url.Parse(p.BaseURL)
		if err != nil {
			return ""
		}
		// A path, not a URL: names with "#" or "?" stay part of it.
		base.Path = raw
		return base.String()
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return ""
	}
	return u.String()
}

// fileExt is the extension of the file, as named or else as linked.
func fileExt(name, link string) string {
	if ext := strings.ToLower(path.Ext(name)); ext != "" {
		return ext
	}
	if u, err := url.Parse(link); err == nil {
		return strings.ToLower(path.Ext(u.Path))
	}
	return ""
}

// result converts one record; false for one that is not listed.
func (p *RhythmVerseProvider) result(s rvSong) (SearchResult, bool) {
	d, f := s.Data.value, s.File.value
	format := strings.ToLower(string(f.Format))
	id := string(f.ID)
	if id == "" || strings.ContainsAny(id, "\n\r") || !rvListed(format) {
		return SearchResult{}, false
	}
	text := func(values ...looseString) string {
		for _, v := range values {
			if clean := strings.TrimSpace(sngmeta.StripTags(string(v))); clean != "" {
				return clean
			}
		}
		return ""
	}
	number := func(values ...looseInt) int {
		for _, v := range values {
			if v.known && v.n > 0 {
				return v.n
			}
		}
		return 0
	}
	r := SearchResult{
		ProviderID: RhythmVerseID, Title: text(f.Title, d.Title), Artist: text(f.Artist, d.Artist),
		Album: text(f.Album, d.Album), Genre: text(f.Genre, d.Genre), Charter: text(f.Charter, f.Author.value.Name),
		DurationMS:  number(f.Length, d.Length) * 1000,
		ModifiedAt:  rvDate(string(cmp.Or(f.Updated, f.Uploaded))),
		AlbumArtURL: p.absolute(string(cmp.Or(f.AlbumArt, d.AlbumArt))),
		Instruments: rvInstruments(f),
	}
	if year := number(f.Year, d.Year); year > 0 {
		r.Year = strconv.Itoa(year)
	}
	r.MissingDifficulties = rvMissing(r.Instruments)

	link := p.absolute(string(cmp.Or(f.DownloadURL, f.ExternalURL)))
	found := resolve.Classify(link)
	ext := fileExt(string(f.Name), link)
	r.DirectDownload = found.Direct && rvPlayable(format) && (ext == ".zip" || ext == ".sng")
	r.DownloadHost = found.Host
	own := resolve.Classify(p.BaseURL + "/").Host
	if found.Host == own {
		r.DownloadHost = "RhythmVerse"
	}
	if !r.DirectDownload {
		switch {
		case strings.HasPrefix(format, "rb"):
			r.ManualFormat = "Rock Band"
		case ext == ".7z" || ext == ".rar" || ext == ".rb3con":
			r.ManualFormat = ext
		}
		// Another host's page opens as it is. Its own download paths do not, so
		// the song's page stands in for them.
		if link != "" && found.Host != own {
			r.ExternalURL = link
		} else {
			r.ExternalURL = p.absolute(string(f.PageURL))
		}
	}
	r.ProviderSongID = p.seal(id, link, r.DirectDownload)
	return r, true
}

// rvDate reads RhythmVerse's times, which name no zone; "" if there is none.
func rvDate(value string) string {
	at, err := time.Parse(time.DateTime, value)
	if err != nil || at.Year() < 2000 {
		return ""
	}
	return at.Format(time.RFC3339)
}

func rvInstruments(f rvFile) []Instrument {
	ratings := map[string]looseInt{
		"guitar": f.Guitar, "guitarcoop": f.GuitarCoop, "rhythm": f.Rhythm, "bass": f.Bass, "drums": f.Drums,
		"keys": f.Keys, "vocals": f.Vocals, "guitarghl": f.GuitarGHL, "bassghl": f.BassGHL,
	}
	levels := map[string][]Track{}
	for key, charted := range f.Difficulties.value {
		if key == "guitar_coop" {
			key = "guitarcoop"
		}
		if _, known := ratings[key]; !known {
			continue
		}
		for _, level := range [][2]string{{"x", "expert"}, {"h", "hard"}, {"m", "medium"}, {"e", "easy"}} {
			if charted.value[level[0]].n > 0 {
				levels[key] = append(levels[key], Track{Difficulty: level[1]})
			}
		}
	}
	var list []Instrument
	for _, name := range instrumentOrder {
		rating, tracks := ratings[name], levels[name]
		if rating.n <= 0 && len(tracks) == 0 {
			continue
		}
		in := Instrument{Name: name, Tracks: tracks}
		if rating.n > 0 {
			intensity := rating.n - 1
			in.Intensity = &intensity
		}
		if name == "vocals" {
			in.Tracks = nil // as other providers list it
		}
		list = append(list, in)
	}
	return list
}

// rvMissing applies the downcharter's rule, if the levels of both are known.
func rvMissing(instruments []Instrument) *bool {
	var counts []noteCount
	for _, in := range instruments {
		if !slices.Contains([]string{"guitar", "bass"}, in.Name) {
			continue
		}
		if len(in.Tracks) == 0 {
			return nil
		}
		for _, t := range in.Tracks {
			counts = append(counts, noteCount{Instrument: in.Name, Difficulty: t.Difficulty, Count: 1})
		}
	}
	return missingDifficulties(counts)
}
