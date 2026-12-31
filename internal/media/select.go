// Package media finds what can be played and shown of a song.
package media

import (
	"path"
	"slices"
	"strings"
)

// The accepted formats, most preferred first.
var (
	audioTypes = [][2]string{{".opus", "audio/ogg; codecs=opus"}, {".ogg", "audio/ogg"}, {".mp3", "audio/mpeg"}, {".wav", "audio/wav"}}
	imageTypes = [][2]string{{".png", "image/png"}, {".jpg", "image/jpeg"}, {".jpeg", "image/jpeg"}, {".webp", "image/webp"}}
)

// stems are the audio files Clone Hero mixes, without the crowd. The first one
// found leads, and the others are kept in step with it.
var stems = []string{"song", "guitar", "bass", "drums", "drums_1", "drums_2", "drums_3", "drums_4",
	"vocals", "vocals_1", "vocals_2", "rhythm", "keys"}

// find returns the index of the file called base in the most preferred of
// types, ignoring case, or -1.
func find(names []string, base string, types [][2]string) int {
	for _, t := range types {
		if i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, base+t[0]) }); i >= 0 {
			return i
		}
	}
	return -1
}

// Audio picks what to play among the names of a song's files: a preview clip
// alone, or else every stem. It returns their positions in names.
func Audio(names []string) (picked []int, clip bool) {
	if i := find(names, "preview", audioTypes); i >= 0 {
		return []int{i}, true
	}
	for _, stem := range stems {
		if i := find(names, stem, audioTypes); i >= 0 {
			picked = append(picked, i)
		}
	}
	return picked, false
}

// IsStem reports whether name is an audio file Clone Hero plays as the song.
func IsStem(name string) bool {
	one := []string{name}
	return slices.ContainsFunc(stems, func(stem string) bool { return find(one, stem, audioTypes) == 0 })
}

// Art returns the position of the album art in names, or -1.
func Art(names []string) int { return find(names, "album", imageTypes) }

// ContentType is the type of an audio or image file picked by Audio or Art.
func ContentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	for _, t := range slices.Concat(audioTypes, imageTypes) {
		if t[0] == ext {
			return t[1]
		}
	}
	return "application/octet-stream"
}
