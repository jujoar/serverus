package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"time"

	"serverus/internal/db"
	"serverus/internal/downcharter"
	"serverus/internal/media"
)

// chartTrack and chartInstrument have the shape of the search results' chart
// metadata, so that the UI shows both alike.
type chartTrack struct {
	Difficulty string `json:"difficulty"`
}

type chartInstrument struct {
	Name      string       `json:"name"`
	Intensity *int         `json:"intensity,omitempty"`
	Drums     string       `json:"drums,omitempty"`
	Tracks    []chartTrack `json:"tracks,omitempty"` // hardest first
}

// instrumentList joins the difficulties found in the notes with the ratings of
// the metadata. The notes decide which instruments there are; the ratings do
// only if the notes told of none.
func instrumentList(parts map[string][]string, ratings string) []chartInstrument {
	var tags db.ChartTags
	if ratings != "" && json.Unmarshal([]byte(ratings), &tags) != nil {
		tags = db.ChartTags{}
	}
	names := map[string]bool{}
	for name := range parts {
		names[name] = true
	}
	if len(names) == 0 {
		for name := range tags.Intensity {
			names[name] = true
		}
	}
	out := make([]chartInstrument, 0, len(names))
	for name := range names {
		instrument := chartInstrument{Name: name}
		if n, ok := tags.Intensity[name]; ok {
			instrument.Intensity = &n
		}
		if name == "drums" {
			instrument.Drums = tags.Drums
		}
		for _, difficulty := range parts[name] {
			instrument.Tracks = append(instrument.Tracks, chartTrack{difficulty})
		}
		out = append(out, instrument)
	}
	slices.SortFunc(out, func(a, b chartInstrument) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// chartSurveys returns what is charted in each of songs, by song ID. Songs not
// surveyed yet are read now, for at most hashBudget: pending counts those left
// for the next request. A song that cannot be read has no entry.
func (s *server) chartSurveys(ctx context.Context, root string, songs []db.Song) (map[int64]db.ChartSurvey, int, error) {
	stored, err := s.store.AllChartSurveys(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := map[int64]db.ChartSurvey{}
	var todo []db.Song
	for _, song := range songs {
		row, ok := stored[song.ID]
		if ok && row.FileSize == song.FileSize && row.ModTime == song.ModTime && row.Version == downcharter.SurveyVersion {
			out[song.ID] = row
		} else if _, failed := s.unreadCharts.Load(unhashable{song.ID, song.FileSize, song.ModTime}); !failed {
			todo = append(todo, song)
		}
	}
	deadline := time.Now().Add(hashBudget)
	for i, song := range todo {
		if i > 0 && (time.Now().After(deadline) || ctx.Err() != nil) {
			return out, len(todo) - i, nil
		}
		survey, ok := s.surveyChart(root, song)
		if !ok {
			s.unreadCharts.Store(unhashable{song.ID, song.FileSize, song.ModTime}, true)
			continue
		}
		if err := s.store.SetChartSurvey(ctx, song.ID, survey); err != nil {
			return nil, 0, err
		}
		out[song.ID] = survey
	}
	return out, 0, nil
}

// surveyChart reads the notes of a song; false if they could not be read at all.
func (s *server) surveyChart(root string, song db.Song) (db.ChartSurvey, bool) {
	survey := db.ChartSurvey{FileSize: song.FileSize, ModTime: song.ModTime,
		Version: downcharter.SurveyVersion, Parts: map[string][]string{}}
	full, info, err := resolve(root, song.FilePath)
	if err == nil && info.IsDir() != (song.FileType == "folder") {
		err = fs.ErrNotExist
	}
	var overview downcharter.Overview
	if err == nil {
		release := media.Shared() // so that a deletion or a rewrite waits for the read
		overview, err = downcharter.Survey(full)
		release()
	}
	if err != nil {
		s.logger.Debug("chart not read", "file_path", song.FilePath, "err", err)
		// A chart that is not understood stays that way; a failing disk may not.
		return survey, !isFileError(err) && !errors.Is(err, fs.ErrNotExist)
	}
	for _, part := range overview.Parts {
		levels := []string{}
		for _, l := range part.Levels {
			levels = append(levels, strings.ToLower(l.String()))
		}
		survey.Parts[part.Name] = levels
	}
	survey.NeedsDownchart = overview.Generatable
	return survey, true
}

// describeCharts fills in what each of listed has charted; songs is the library
// they are of. A mirror is never told that difficulties are missing, as it
// cannot generate them.
func (s *server) describeCharts(ctx context.Context, root string, songs []db.Song, listed []*manifestSong) (int, error) {
	byID := map[int64]db.Song{}
	for _, song := range songs {
		byID[song.ID] = song
	}
	var wanted []db.Song
	seen := map[int64]bool{}
	for _, l := range listed {
		if song, ok := byID[l.ID]; ok && !seen[l.ID] {
			seen[l.ID] = true
			wanted = append(wanted, song)
		}
	}
	surveys, pending, err := s.chartSurveys(ctx, root, wanted)
	if err != nil {
		return 0, err
	}
	// Videos are read from disk each time: they come and go without a rescan.
	describeVideos(root, byID, listed)
	for _, l := range listed {
		if survey, ok := surveys[l.ID]; ok {
			l.Instruments = instrumentList(survey.Parts, byID[l.ID].ChartTags)
			l.NeedsDownchart = survey.NeedsDownchart && !s.readOnly()
		}
	}
	return pending, nil
}

// missingDifficulties keeps the songs the downcharter can add difficulties to.
func (s *server) missingDifficulties(ctx context.Context, root string, songs []db.Song) ([]db.Song, int, error) {
	if s.readOnly() {
		return songs[:0], 0, nil
	}
	surveys, pending, err := s.chartSurveys(ctx, root, songs)
	if err != nil {
		return nil, 0, err
	}
	return slices.DeleteFunc(songs, func(song db.Song) bool { return !surveys[song.ID].NeedsDownchart }), pending, nil
}
