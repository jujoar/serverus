// Package yarg reads and writes YARG's playlist files and finds where YARG keeps
// them. It is written from the file formats alone.
package yarg

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

// FavoritesFile is the playlist YARG keeps its favorites in. Serverus only ever
// reads it.
const FavoritesFile = "favorites.json"

// Ext is what YARG's playlist files end in.
const Ext = ".json"

// MaxFileBytes bounds what is read of a playlist.
const MaxFileBytes = 4 << 20

// ErrPlaylist: not a playlist file.
var ErrPlaylist = errors.New("not a YARG playlist")

// Playlist is the content of a playlists file.
type Playlist struct {
	Name, Author, ID string
	SongHashes       []string // upper-case hex SHA-1 of each song's chart file
}

type file struct {
	Name       string   `json:"Name"`
	Author     string   `json:"Author"`
	ID         string   `json:"Id"`
	SongHashes []string `json:"SongHashes"`
}

var guid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ValidID reports whether id is a GUID as YARG writes one.
func ValidID(id string) bool { return guid.MatchString(strings.ToLower(id)) }

// hashOf takes a hash as YARG writes it, or as older versions did: an object
// with its bytes in base64. "" if it is neither.
func hashOf(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		var old struct{ HashBytes string }
		if json.Unmarshal(raw, &old) != nil {
			return ""
		}
		sum, err := base64.StdEncoding.DecodeString(old.HashBytes)
		if err != nil {
			return ""
		}
		text = hex.EncodeToString(sum)
	}
	if sum, err := hex.DecodeString(text); err != nil || len(sum) != 20 {
		return ""
	}
	return strings.ToUpper(text)
}

// Parse reads a playlist. Entries that are no hash are left out.
func Parse(data []byte) (Playlist, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if len(data) > MaxFileBytes {
		return Playlist{}, ErrPlaylist
	}
	var in struct {
		Name       *string
		Author     string
		ID         string `json:"Id"`
		SongHashes *[]json.RawMessage
	}
	if json.Unmarshal(data, &in) != nil || in.Name == nil || in.SongHashes == nil {
		return Playlist{}, ErrPlaylist
	}
	p := Playlist{Name: *in.Name, Author: in.Author, ID: strings.ToLower(in.ID), SongHashes: []string{}}
	for _, raw := range *in.SongHashes {
		if hash := hashOf(raw); hash != "" {
			p.SongHashes = append(p.SongHashes, hash)
		}
	}
	return p, nil
}

// Encode writes the file of p. The list is never null, which YARG would not take.
func Encode(p Playlist) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(file{p.Name, p.Author, p.ID, append([]string{}, p.SongHashes...)})
	return b.Bytes(), err
}

// Same reports whether two playlists are the same to YARG. Who made them does
// not matter.
func Same(a, b Playlist) bool {
	return a.Name == b.Name && strings.EqualFold(a.ID, b.ID) && slices.Equal(a.SongHashes, b.SongHashes)
}

// Names Windows keeps for devices, also with an extension.
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)

// FileName is the name YARG gives the file of a playlist, so that it finds the
// file again when it changes, renames or deletes it: the first 20 characters of
// the name, all but letters and digits of ASCII as "_", and the ID's start.
func FileName(name, id string) string {
	units := utf16.Encode([]rune(name))
	stem := make([]byte, 0, 20)
	for _, u := range units[:min(len(units), 20)] {
		if u < 128 && (u >= '0' && u <= '9' || u|32 >= 'a' && u|32 <= 'z') {
			stem = append(stem, byte(u))
		} else {
			stem = append(stem, '_')
		}
	}
	if reserved.Match(stem) {
		stem = append([]byte{'_'}, stem...)
	}
	short := strings.Map(func(r rune) rune {
		if strings.ContainsRune("0123456789abcdef", r) {
			return r
		}
		return -1
	}, strings.ToLower(id))
	return string(stem) + "." + short[:min(len(short), 8)] + Ext
}
