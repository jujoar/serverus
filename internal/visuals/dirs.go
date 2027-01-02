package visuals

import (
	"os"
	"path/filepath"
	"strings"
)

const customName = "Custom"

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// DefaultDir is the Custom folder of the Clone Hero that plays songsDir: the one
// beside the songs folder, as in a portable install, else that in Documents.
// It may not exist yet. home "" leaves only the first; "" if there is none.
func DefaultDir(songsDir, home string) string {
	if songsDir != "" {
		if beside := filepath.Join(filepath.Dir(songsDir), customName); isDir(beside) {
			return beside
		}
	}
	if home == "" {
		return ""
	}
	documents := filepath.Join(home, "Documents", "Clone Hero")
	oneDrive := filepath.Join(home, "OneDrive", "Documents", "Clone Hero")
	for _, game := range []string{documents, oneDrive} {
		if dir := filepath.Join(game, customName); isDir(dir) {
			return dir
		}
	}
	if !isDir(documents) && isDir(oneDrive) {
		documents = oneDrive
	}
	return filepath.Join(documents, customName)
}

// CheckDir accepts only an existing local folder named Custom, so that the
// setting cannot be used to serve other files. It returns an error code.
func CheckDir(path string) string {
	switch {
	case !filepath.IsAbs(path):
		return "custom_path_relative"
	case strings.HasPrefix(filepath.ToSlash(path), "//"): // network and device paths
		return "custom_path_network"
	case !strings.EqualFold(filepath.Base(path), customName):
		return "custom_path_name"
	case !isDir(path):
		return "custom_path_missing"
	}
	return ""
}

// Exists reports whether the Custom folder is there.
func Exists(root string) bool { return root != "" && isDir(root) }
