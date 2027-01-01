package yarg

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Channels are the builds of YARG that keep their data apart, the one used
// unless another is chosen first.
var Channels = []string{"release", "nightly"}

// PlaylistsName is what YARG calls its playlists folder.
const PlaylistsName = "playlists"

// Install is the data folder of one channel.
type Install struct {
	Channel     string   `json:"channel"`
	DataDir     string   `json:"data_path"`
	SongFolders []string `json:"song_folders"` // as settings.json lists them
}

// Base is where YARG keeps the data of its channels on Windows, or "" where that
// is not known.
func Base() string {
	home := os.Getenv("USERPROFILE")
	if runtime.GOOS != "windows" || home == "" {
		return ""
	}
	return filepath.Join(home, "AppData", "LocalLow", "YARC", "YARG")
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// channels are those with a data folder below base.
func channels(base string) []string {
	if base == "" {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(Channels), func(c string) bool { return !isDir(filepath.Join(base, c)) })
}

// Detect lists the channels found below base. It only reads.
func Detect(base string) []Install {
	list := []Install{}
	for _, channel := range channels(base) {
		dir := filepath.Join(base, channel)
		list = append(list, Install{channel, dir, songFolders(filepath.Join(dir, "settings.json"))})
	}
	return list
}

func songFolders(path string) []string {
	var settings struct{ SongFolders []string }
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		var data []byte
		if data, err = io.ReadAll(io.LimitReader(f, 1<<20)); err == nil {
			err = json.Unmarshal(data, &settings)
		}
	}
	if err != nil || settings.SongFolders == nil {
		return []string{}
	}
	return settings.SongFolders
}

// PlaylistsDir is the folder playlists go to: override if set, else that of the
// chosen channel, else of the first found. "" if there is none.
func PlaylistsDir(base, override, channel string) string {
	if override != "" {
		return override
	}
	found := channels(base)
	if len(found) == 0 {
		return ""
	}
	if !slices.Contains(found, channel) {
		channel = found[0]
	}
	return filepath.Join(base, channel, PlaylistsName)
}

// ScoresPath is the scores.db that is read: override if set, else that of the
// chosen channel, else of the first that has one, else of the first found. "" if
// there is no channel.
func ScoresPath(base, override, channel string) string {
	if override != "" {
		return override
	}
	found := channels(base)
	if len(found) == 0 {
		return ""
	}
	file := func(c string) string { return filepath.Join(base, c, "scores", ScoresName) }
	if !slices.Contains(found, channel) {
		channel = found[0]
		if i := slices.IndexFunc(found, func(c string) bool {
			_, err := os.Stat(file(c))
			return err == nil
		}); i >= 0 {
			channel = found[i]
		}
	}
	return file(channel)
}

// CheckDir accepts only an existing local folder called playlists, so that the
// setting cannot be used to write elsewhere. It returns an error code.
func CheckDir(path string) string {
	switch {
	case !filepath.IsAbs(path):
		return "yarg_path_relative"
	case strings.HasPrefix(filepath.ToSlash(path), "//"): // network and device paths
		return "yarg_path_network"
	case !strings.EqualFold(filepath.Base(path), PlaylistsName):
		return "yarg_path_name"
	case !isDir(path):
		return "yarg_path_missing"
	}
	return ""
}
