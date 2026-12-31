package server

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"serverus/internal/db"
	"serverus/internal/media"
	"serverus/internal/sngmeta"
	"serverus/internal/songini"
)

var errNoIni = errors.New("the song has no song.ini, rescan first")

// librarySong resolves {songId} to a catalog entry that is on disk, writing the
// error response on failure.
func (s *server) librarySong(w http.ResponseWriter, r *http.Request) (root string, song db.Song, full string, ok bool) {
	if _, ok := s.queueGame(w, r); !ok {
		return "", song, "", false
	}
	id, err := strconv.ParseInt(r.PathValue("songId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return "", song, "", false
	}
	_, root, songs, found := s.gameSongs(w, r)
	if !found {
		return "", song, "", false
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, "song not found")
		return "", song, "", false
	}
	song = songs[i]
	full, info, err := resolve(root, song.FilePath)
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
	case errors.Is(err, fs.ErrNotExist) || (err == nil && info.IsDir() != (song.FileType == "folder")):
		writeErrorCode(w, http.StatusConflict, "song_changed", errSongChanged.Error())
	case err != nil:
		internalError(w, err)
	default:
		return root, song, full, true
	}
	return "", song, "", false
}

// readIni loads the song.ini directly inside dir, and returns its path.
func readIni(dir string) (string, *songini.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.EqualFold(e.Name(), "song.ini") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			return "", nil, err
		}
		if info.Size() > maxIniSize {
			return "", nil, fmt.Errorf("%s is too large", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", nil, err
		}
		return path, songini.Parse(data), nil
	}
	return "", nil, errNoIni
}

// shown is the value of a field as the editor gets it.
func shown(values map[string]string, field string) string {
	if field == "charter" && values[field] == "" {
		return values["frets"] // the name older charts use
	}
	return values[field]
}

// writeSongIni answers with the editable settings of a song. A .sng is shown
// but not edited: rewriting the package could corrupt it.
func (s *server) writeSongIni(w http.ResponseWriter, song db.Song, full string) {
	var values map[string]string
	reason := ""
	switch {
	case song.FileType != "folder":
		reason = "sng"
		f, err := os.Open(full)
		if err != nil {
			internalError(w, err)
			return
		}
		defer f.Close()
		if values, err = sngmeta.Read(f); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "the song cannot be read")
			return
		}
	default:
		_, file, err := readIni(full)
		if errors.Is(err, errNoIni) {
			writeErrorCode(w, http.StatusConflict, "song_changed", err.Error())
			return
		}
		if err != nil {
			internalError(w, err)
			return
		}
		values = file.Values()
		if s.readOnly() {
			reason = "read_only"
		}
	}
	fields := map[string]string{}
	for _, field := range iniFields {
		fields[field] = shown(values, field)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"song_id": song.ID, "file_type": song.FileType, "file_path": song.FilePath, "file_hash": song.FileHash,
		"editable": reason == "", "reason": reason, "fields": fields,
	})
}

func (s *server) getSongIni(w http.ResponseWriter, r *http.Request) {
	release := media.Shared()
	defer release()
	if _, song, full, ok := s.librarySong(w, r); ok {
		s.writeSongIni(w, song, full)
	}
}
