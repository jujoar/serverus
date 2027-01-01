package server

import (
	"cmp"
	"context"
	"errors"
	"net/http"

	"serverus/internal/db"
	"serverus/internal/setlists"
	"serverus/internal/yarg"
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
	// YargFile is its YARG playlist; absent where this computer keeps none.
	YargFile *setlists.File `json:"yarg_file,omitempty"`
}

func summarize(s db.Setlist, report setlists.Report) setlistSummary {
	name := s.Name
	plain(&name)
	out := setlistSummary{ID: s.ID, Name: name, Count: len(s.Items), UpdatedAt: s.UpdatedAt, File: report.Files[s.ID]}
	if report.YARG.Dir != "" {
		file := report.YARG.Files[s.ID]
		out.YargFile = &file
	}
	return out
}

type setlistItemView struct {
	MD5    string `json:"song_md5"` // "" for a song only YARG has named
	SHA1   string `json:"song_sha1,omitempty"`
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
	YargRunning   bool `json:"yarg_running"`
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
	case errors.Is(err, yarg.ErrPlaylist):
		writeErrorCode(w, http.StatusConflict, "setlist_bad_playlist", yarg.ErrPlaylist.Error())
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
		"yarg_running": s.yargRunning(), "writable": !s.readOnly() && isAdmin(r), "importable": 0}
	// Only those who can import are told of files to import.
	canImport := !s.readOnly() && isAdmin(r)
	if canImport {
		body["importable"] = s.importable(r.Context(), setlists.CloneHero)
	}
	if report.YARG.Dir != "" {
		ofYarg := map[string]any{"folder": report.YARG.Folder, "importable": 0, "favorites": 0}
		if canImport {
			favorites, err := s.setlists.Favorites(r.Context())
			if err != nil {
				s.logger.Warn("YARG favorites not read", "err", err)
			}
			ofYarg["importable"], ofYarg["favorites"] = s.importable(r.Context(), setlists.YARG), favorites
		}
		body["yarg"] = ofYarg
	}
	writeJSON(w, http.StatusOK, body)
}

// importable counts the files of a target that could be imported.
func (s *server) importable(ctx context.Context, target string) int {
	files, err := s.setlists.Unmanaged(ctx, target)
	if err != nil {
		s.logger.Warn("setlists folder not read", "target", target, "err", err)
	}
	n := 0
	for _, f := range files {
		if f.Valid {
			n++
		}
	}
	return n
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
		GameRunning: s.gameRunning(), YargRunning: s.yargRunning(), Writable: !s.readOnly() && isAdmin(r)}
	byHash := map[string]db.Song{}
	if len(list.Items) > 0 {
		wanted := map[string]bool{}
		for _, item := range list.Items {
			wanted[cmp.Or(item.MD5, item.SHA1)] = true
		}
		index, pending, err := s.hashIndex(r.Context(), root, songs, wanted)
		if err != nil {
			internalError(w, err)
			return
		}
		view.Pending = pending
		plainSongs(songs)
		for _, song := range songs {
			for _, hash := range index[song.ID].MD5s {
				byHash[hash] = song
			}
			if sha1 := index[song.ID].SHA1; sha1 != "" {
				byHash[sha1] = song
			}
		}
	}
	var listed []*manifestSong
	for i, item := range list.Items {
		row := setlistItemView{MD5: item.MD5, SHA1: item.SHA1, Speed: item.Speed, Title: item.Title, Artist: item.Artist}
		plain(&row.Title, &row.Artist)
		if song, found := byHash[cmp.Or(item.MD5, item.SHA1)]; found {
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
