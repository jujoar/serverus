package server

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"serverus/internal/diskspace"
	"serverus/internal/media"
	"serverus/internal/scanner"
	"serverus/internal/songini"
)

// The settings of a song.ini that the editor shows and may change.
var iniFields = []string{"name", "artist", "album", "genre", "year", "charter",
	"song_length", "preview_start_time", "delay", "loading_phrase"}

const (
	maxIniSize  = 1 << 20
	maxIniValue = 2000
)

// validValue reports whether value may be written for field. A line break would
// add settings of its own.
func validValue(field, value string) bool {
	if !utf8.ValidString(value) || len(value) > maxIniValue || strings.ContainsFunc(value, unicode.IsControl) {
		return false
	}
	lowest := 0
	switch field {
	case "name", "artist":
		return value != ""
	case "preview_start_time":
		lowest = -1 // the game's "not set"
	case "delay":
		lowest = -1 << 31
	case "song_length":
	default:
		return true
	}
	n, err := strconv.Atoi(value)
	return value == "" || (err == nil && n >= lowest)
}

// patchSongIni changes the fields that are sent, leaving the rest of the
// song.ini as it was, and re-indexes the song so that peers fetch it.
func (s *server) patchSongIni(w http.ResponseWriter, r *http.Request) {
	if s.readOnly() {
		writeErrorCode(w, http.StatusForbidden, "read_only_node", "this node is read-only: edit songs on a read-write node")
		return
	}
	var body struct {
		Fields   map[string]string `json:"fields"`
		FileHash string            `json:"file_hash"` // optional: refuse if the song changed since
	}
	if !readJSON(w, r, &body) {
		return
	}
	for field, value := range body.Fields {
		body.Fields[field] = strings.TrimSpace(value)
		if !slices.Contains(iniFields, field) || !validValue(field, body.Fields[field]) {
			writeErrorCode(w, http.StatusBadRequest, "invalid_value", "invalid value for "+field)
			return
		}
	}
	// Held to the end: no scan, deletion or peer sync may move the song meanwhile.
	defer scanner.Lock()()
	root, song, full, ok := s.librarySong(w, r)
	if !ok {
		return
	}
	if song.FileType != "folder" {
		writeErrorCode(w, http.StatusConflict, "sng_read_only", ".sng packages cannot be edited")
		return
	}
	if body.FileHash != "" && song.FileHash != "" && body.FileHash != song.FileHash {
		writeErrorCode(w, http.StatusConflict, "song_changed", "the song changed since it was opened")
		return
	}
	path, file, err := readIni(full)
	if err != nil {
		internalError(w, err)
		return
	}
	values, changed := file.Values(), false
	for _, field := range iniFields { // in order, so that new settings are too
		value, sent := body.Fields[field]
		if !sent || value == shown(values, field) {
			continue
		}
		file.Set(field, value)
		if _, old := values["frets"]; old && field == "charter" {
			file.Set("frets", value) // or it would show through an empty charter
		}
		changed = true
	}
	if changed {
		release := media.Exclusive()
		err = songini.WriteFile(path, scanner.TempPrefix, file.Bytes())
		release()
		switch {
		case diskspace.IsDiskFull(err):
			writeError(w, http.StatusInsufficientStorage, err.Error())
			return
		case err != nil:
			s.logger.Warn("song.ini could not be written", "song_id", song.ID, "err", err)
			writeErrorCode(w, http.StatusConflict, "song_in_use", songInUse)
			return
		}
		updated, err := scanner.ScanOne(song.GameID, os.DirFS(root), song.FilePath, true)
		if err == nil { // a new hash bumps modified_at for peers
			err = s.store.UpsertSong(context.WithoutCancel(r.Context()), updated)
		}
		if err != nil {
			internalError(w, err)
			return
		}
		song.FileHash = updated.FileHash
		s.logger.Info("song.ini edited", "game_id", song.GameID, "file_path", song.FilePath)
		s.triggerSync()
	}
	s.writeSongIni(w, song, full)
}
