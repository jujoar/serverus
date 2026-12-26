package server

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type songDir struct {
	Path   string `json:"path"`
	Source string `json:"source"` // settings.ini, registry or common
	Exists bool   `json:"exists"`
}

// detectSongDirs lists candidate Clone Hero songs folders, best first. Folders
// named in settings.ini are listed even if missing; the others only if present.
func detectSongDirs(home string, installDirs []string) []songDir {
	found := []songDir{}
	seen := map[string]bool{}
	add := func(path, source string) {
		path = filepath.Clean(path)
		key := path
		if runtime.GOOS == "windows" {
			key = strings.ToLower(path)
		}
		info, err := os.Stat(path)
		exists := err == nil && info.IsDir()
		if !seen[key] && (exists || source == "settings.ini") {
			seen[key] = true
			found = append(found, songDir{Path: path, Source: source, Exists: exists})
		}
	}

	documents := filepath.Join(home, "Documents", "Clone Hero")
	oneDrive := filepath.Join(home, "OneDrive", "Documents", "Clone Hero")
	music := filepath.Join(home, "Music", "Clone Hero")

	settings := []string{filepath.Join(documents, "settings.ini"), filepath.Join(oneDrive, "settings.ini")}
	for _, root := range append([]string{documents, oneDrive, music}, installDirs...) {
		settings = append(settings, filepath.Join(root, "PlayerData", "settings.ini"))
	}
	for _, ini := range settings {
		data, err := os.ReadFile(ini)
		if err != nil {
			continue // most candidates do not exist
		}
		for _, path := range iniSongDirs(string(data)) {
			add(path, "settings.ini")
		}
	}
	for _, root := range installDirs {
		add(filepath.Join(root, "PlayerData", "Songs"), "registry")
		add(filepath.Join(root, "Songs"), "registry")
	}
	add(filepath.Join(music, "PlayerData", "Songs"), "common")
	add(filepath.Join(documents, "PlayerData", "Songs"), "common")
	add(filepath.Join(documents, "Songs"), "common")
	add(filepath.Join(oneDrive, "Songs"), "common")
	return found
}

// iniSongDirs returns the absolute pathN values of the [directories] section.
func iniSongDirs(data string) (dirs []string) {
	inSection := false
	for line := range strings.Lines(strings.TrimPrefix(data, "\ufeff")) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inSection = strings.EqualFold(line, "[directories]")
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		number, isPath := strings.CutPrefix(strings.ToLower(strings.TrimSpace(key)), "path")
		if !inSection || !ok || !isPath || number == "" || strings.Trim(number, "0123456789") != "" {
			continue
		}
		if value = strings.Trim(strings.TrimSpace(value), `"`); filepath.IsAbs(value) {
			dirs = append(dirs, value)
		}
	}
	return dirs
}
