package server

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"serverus/internal/db"
	"serverus/internal/media"
	"serverus/internal/scores"
	"serverus/internal/setlists"
)

var (
	errSetlistStale   = errors.New("the setlist changed meanwhile")
	errSetlistHasSong = errors.New("the song is in the setlist already")
	errSetlistFull    = errors.New("the setlist is full")
	errSetlistItems   = errors.New("items must be songs of the setlist, with speeds from 5 to 5000")
)

// setlistEdit lets h change setlists, which a mirror does not, and writes the
// files afterwards.
func (s *server) setlistEdit(h func(w http.ResponseWriter, r *http.Request, gameID string)) http.HandlerFunc {
	return s.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
		gameID, ok := s.setlistGame(w, r)
		if !ok {
			return
		}
		if s.readOnly() {
			writeErrorCode(w, http.StatusForbidden, "read_only_node", "this node is read-only: edit setlists on a read-write node")
			return
		}
		h(w, r, gameID)
	})
}

// freeName cleans a setlist name that no setlist but id has, writing the error
// response otherwise.
func (s *server) freeName(w http.ResponseWriter, r *http.Request, gameID, id, name string) (string, bool) {
	name, ok := setlists.CleanName(name)
	if !ok {
		writeErrorCode(w, http.StatusBadRequest, "setlist_name_invalid", "a setlist name has 1 to 80 characters")
		return "", false
	}
	lists, err := s.store.ListSetlists(r.Context(), false)
	if err != nil {
		internalError(w, err)
		return "", false
	}
	if slices.ContainsFunc(lists, func(l db.Setlist) bool {
		return l.ID != id && l.GameID == gameID && strings.EqualFold(l.Name, name)
	}) {
		writeErrorCode(w, http.StatusConflict, "setlist_name_taken", "there is a setlist of that name")
		return "", false
	}
	return name, true
}

func (s *server) createSetlist(w http.ResponseWriter, r *http.Request, gameID string) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name, ok := s.freeName(w, r, gameID, "", req.Name)
	if !ok {
		return
	}
	list, err := s.store.CreateSetlist(r.Context(), gameID, name, s.cfg.NodeID, nil)
	if err != nil {
		internalError(w, err)
		return
	}
	s.writeSetlist(w, r, http.StatusCreated, list.ID)
}

func (s *server) renameSetlist(w http.ResponseWriter, r *http.Request, gameID string) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	id := r.PathValue("setlistId")
	name, ok := s.freeName(w, r, gameID, id, req.Name)
	if !ok {
		return
	}
	if _, err := s.store.ChangeSetlist(r.Context(), id, s.cfg.NodeID, func(l *db.Setlist) error {
		l.Name = name
		return nil
	}); err != nil {
		writeSetlistError(w, err)
		return
	}
	s.writeSetlist(w, r, http.StatusOK, id)
}

func (s *server) deleteSetlist(w http.ResponseWriter, r *http.Request, _ string) {
	id := r.PathValue("setlistId")
	if err := s.store.DeleteSetlist(r.Context(), id, s.cfg.NodeID); err != nil {
		writeSetlistError(w, err)
		return
	}
	s.setlists.Refresh(context.WithoutCancel(r.Context()))
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

// addSetlistSong puts a library song at the end of a setlist, at normal speed.
func (s *server) addSetlistSong(w http.ResponseWriter, r *http.Request, _ string) {
	var req struct {
		SongID int64 `json:"song_id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	_, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.ID == req.SongID })
	if i < 0 {
		writeError(w, http.StatusNotFound, "song not found")
		return
	}
	song := songs[i]
	hash, all, err := s.setlistHash(r.Context(), root, song)
	if err != nil {
		internalError(w, err)
		return
	}
	if hash == "" {
		writeErrorCode(w, http.StatusConflict, "setlist_unhashable", "this song has no chart file that can be read")
		return
	}
	plain(&song.Title, &song.Artist)
	list, err := s.store.ChangeSetlist(r.Context(), r.PathValue("setlistId"), s.cfg.NodeID, func(l *db.Setlist) error {
		if slices.ContainsFunc(l.Items, func(item db.SetlistItem) bool { return slices.Contains(all, item.MD5) }) {
			return errSetlistHasSong
		}
		if len(l.Items) >= setlists.MaxEntries {
			return errSetlistFull
		}
		l.Items = append(l.Items, db.SetlistItem{MD5: hash, Speed: setlists.NormalSpeed, Title: song.Title, Artist: song.Artist})
		return nil
	})
	if err != nil {
		writeSetlistError(w, err)
		return
	}
	s.writeSetlist(w, r, http.StatusOK, list.ID)
}

// setlistHash returns the hash a setlist names the song by, and every hash that
// means the same song.
func (s *server) setlistHash(ctx context.Context, root string, song db.Song) (string, []string, error) {
	all, err := s.chartHashes(ctx, root, song)
	if err != nil || len(all) == 0 {
		return "", nil, err
	}
	full, info, err := resolve(root, song.FilePath)
	if err == nil && info.IsDir() != (song.FileType == "folder") {
		err = fs.ErrNotExist
	}
	hash := ""
	if err == nil {
		release := media.Shared()
		hash, err = scores.SetlistHash(full, info.IsDir())
		release()
	}
	if err != nil {
		s.logger.Debug("chart not hashed", "file_path", song.FilePath, "err", err)
		return "", nil, nil
	}
	return hash, all, nil
}

// setSetlistItems reorders, removes and sets speeds: items are those to keep, in
// order. version is the updated_at they were read at.
func (s *server) setSetlistItems(w http.ResponseWriter, r *http.Request, _ string) {
	var req struct {
		Version string `json:"version"`
		Items   []struct {
			MD5   string `json:"song_md5"`
			Speed int    `json:"speed_pct"`
		} `json:"items"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Items == nil {
		writeError(w, http.StatusBadRequest, "items is required")
		return
	}
	id := r.PathValue("setlistId")
	_, err := s.store.ChangeSetlist(r.Context(), id, s.cfg.NodeID, func(l *db.Setlist) error {
		if l.UpdatedAt != req.Version {
			return errSetlistStale
		}
		// Each song there can be kept once, so nothing new comes in this way.
		left := map[string][]db.SetlistItem{}
		for _, item := range l.Items {
			left[item.MD5] = append(left[item.MD5], item)
		}
		items := make([]db.SetlistItem, len(req.Items))
		for i, want := range req.Items {
			found := left[want.MD5]
			if len(found) == 0 || want.Speed < setlists.MinSpeed || want.Speed > setlists.MaxSpeed {
				return errSetlistItems
			}
			items[i], left[want.MD5] = found[0], found[1:]
			items[i].Speed = want.Speed
		}
		l.Items = items
		return nil
	})
	if err != nil {
		writeSetlistError(w, err)
		return
	}
	s.writeSetlist(w, r, http.StatusOK, id)
}
