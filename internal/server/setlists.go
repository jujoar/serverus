package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"serverus/internal/db"
	"serverus/internal/setlists"
)

// WithSetlists keeps the setlists' files on this computer with manager. Without
// it they are only stored, and no file is read or written.
func WithSetlists(manager *setlists.Manager) Option {
	return func(s *server) {
		if manager != nil {
			s.setlists = manager
		}
	}
}

type setlistSummary struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Count     int           `json:"count"`
	UpdatedAt string        `json:"updated_at"` // also the version of its songs
	File      setlists.File `json:"file"`
}

func summarize(s db.Setlist, report setlists.Report) setlistSummary {
	name := s.Name
	plain(&name)
	return setlistSummary{ID: s.ID, Name: name, Count: len(s.Items), UpdatedAt: s.UpdatedAt, File: report.Files[s.ID]}
}

type setlistItemView struct {
	MD5    string `json:"song_md5"`
	Speed  int    `json:"speed_pct"`
	Title  string `json:"title"` // "" if no node has told
	Artist string `json:"artist"`
	// Song is the library song; absent while it is not installed here.
	Song *manifestSong `json:"song,omitempty"`
}

type setlistView struct {
	setlistSummary
	Items []setlistItemView `json:"items"`
	// Pending counts the library songs still to be matched with the setlist.
	Pending       int  `json:"pending"`
	ChartsPending int  `json:"charts_pending"`
	GameRunning   bool `json:"game_running"`
	Writable      bool `json:"writable"`
}

// setlistGame resolves {gameId}, which must be the one with setlists.
func (s *server) setlistGame(w http.ResponseWriter, r *http.Request) (string, bool) {
	gameID, ok := s.queueGame(w, r)
	if ok && gameID != setlists.GameID {
		writeError(w, http.StatusNotFound, "this game has no setlists")
		return "", false
	}
	return gameID, ok
}

// writeSetlistError answers with what is wrong about a setlist request.
func writeSetlistError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, db.ErrNoSetlist):
		writeErrorCode(w, http.StatusNotFound, "setlist_not_found", db.ErrNoSetlist.Error())
	case errors.Is(err, errSetlistStale):
		writeErrorCode(w, http.StatusConflict, "setlist_stale", errSetlistStale.Error())
	case errors.Is(err, errSetlistHasSong):
		writeErrorCode(w, http.StatusConflict, "setlist_has_song", errSetlistHasSong.Error())
	case errors.Is(err, errSetlistFull):
		writeErrorCode(w, http.StatusConflict, "setlist_full", errSetlistFull.Error())
	case errors.Is(err, errSetlistItems):
		writeError(w, http.StatusBadRequest, errSetlistItems.Error())
	case errors.Is(err, setlists.ErrNoFile):
		writeErrorCode(w, http.StatusConflict, "setlist_no_file", setlists.ErrNoFile.Error())
	case errors.Is(err, setlists.ErrHeader), errors.Is(err, setlists.ErrTruncated),
		errors.Is(err, setlists.ErrOversized), errors.Is(err, setlists.ErrEntry):
		writeErrorCode(w, http.StatusConflict, "setlist_bad_file", err.Error())
	case errors.Is(err, setlists.ErrAction):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		internalError(w, err)
	}
}

// listSetlists also writes out what is not yet on disk.
func (s *server) listSetlists(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.setlistGame(w, r)
	if !ok {
		return
	}
	report, err := s.setlists.Apply(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	lists, err := s.store.ListSetlists(r.Context(), false)
	if err != nil {
		internalError(w, err)
		return
	}
	out := []setlistSummary{}
	for _, list := range lists {
		if list.GameID == gameID {
			out = append(out, summarize(list, report))
		}
	}
	body := map[string]any{"setlists": out, "folder": report.Folder, "game_running": s.gameRunning(),
		"writable": !s.readOnly() && isAdmin(r), "importable": 0}
	// Only those who can import are told of files to import.
	if !s.readOnly() && isAdmin(r) {
		files, err := s.setlists.Unmanaged(r.Context())
		if err != nil {
			s.logger.Warn("setlists folder not read", "err", err)
		}
		importable := 0
		for _, f := range files {
			if f.Valid {
				importable++
			}
		}
		body["importable"] = importable
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *server) getSetlist(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.setlistGame(w, r); !ok {
		return
	}
	s.writeSetlist(w, r, http.StatusOK, r.PathValue("setlistId"))
}

// writeSetlist answers with a setlist and what the library has of its songs.
func (s *server) writeSetlist(w http.ResponseWriter, r *http.Request, status int, id string) {
	report, err := s.setlists.Apply(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	list, err := s.store.GetSetlist(r.Context(), id)
	if err != nil {
		writeSetlistError(w, err)
		return
	}
	root := s.cfg.Server.SongsDirs[setlists.GameID]
	songs, err := s.store.ListSongsByGame(r.Context(), setlists.GameID)
	if err != nil {
		internalError(w, err)
		return
	}
	view := setlistView{setlistSummary: summarize(list, report), Items: make([]setlistItemView, len(list.Items)),
		GameRunning: s.gameRunning(), Writable: !s.readOnly() && isAdmin(r)}
	byHash := map[string]db.Song{}
	if len(list.Items) > 0 {
		wanted := map[string]bool{}
		for _, item := range list.Items {
			wanted[item.MD5] = true
		}
		index, pending, err := s.chartIndex(r.Context(), root, songs, wanted)
		if err != nil {
			internalError(w, err)
			return
		}
		view.Pending = pending
		plainSongs(songs)
		for _, song := range songs {
			for _, hash := range index[song.ID] {
				byHash[hash] = song
			}
		}
	}
	var listed []*manifestSong
	for i, item := range list.Items {
		row := setlistItemView{MD5: item.MD5, Speed: item.Speed, Title: item.Title, Artist: item.Artist}
		plain(&row.Title, &row.Artist)
		if song, found := byHash[item.MD5]; found {
			match := listedSong(song)
			row.Song, row.Title, row.Artist = &match, song.Title, song.Artist
			listed = append(listed, &match)
		}
		view.Items[i] = row
	}
	if view.ChartsPending, err = s.describeCharts(r.Context(), root, songs, listed); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, status, view)
}

// How long one request may go on reading charts to learn the names of the songs
// of an imported file.
const namingBudget = 20 * time.Second

// setlistNames looks the charts up in the library.
func (s *server) setlistNames(ctx context.Context) setlists.Namer {
	return func(md5s []string) map[string]setlists.Names {
		out := map[string]setlists.Names{}
		root := s.cfg.Server.SongsDirs[setlists.GameID]
		songs, err := s.store.ListSongsByGame(ctx, setlists.GameID)
		if err != nil {
			s.logger.Warn("setlist songs not named", "err", err)
			return out
		}
		wanted := map[string]bool{}
		for _, hash := range md5s {
			wanted[hash] = true
		}
		var index map[int64][]string
		for deadline := time.Now().Add(namingBudget); ; {
			found, pending, err := s.chartIndex(ctx, root, songs, wanted)
			if err != nil {
				s.logger.Warn("setlist songs not named", "err", err)
				return out
			}
			index = found
			if pending == 0 || ctx.Err() != nil || time.Now().After(deadline) {
				break
			}
		}
		plainSongs(songs)
		for _, song := range songs {
			for _, hash := range index[song.ID] {
				if wanted[hash] {
					out[hash] = setlists.Names{Title: song.Title, Artist: song.Artist}
				}
			}
		}
		return out
	}
}
