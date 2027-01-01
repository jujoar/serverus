package setlists

import (
	"os"
	"path/filepath"
	"strings"
)

// FolderName is what Clone Hero calls its setlists folder.
const FolderName = "Setlists"

// DefaultDir is where Clone Hero keeps its setlists: in Documents, or in the
// Documents that OneDrive holds if only that has a Clone Hero folder. "" if the
// home folder is unknown.
func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return defaultDirIn(home)
}

func defaultDirIn(home string) string {
	game := filepath.Join(home, "Documents", "Clone Hero")
	if !isDir(game) {
		if other := filepath.Join(home, "OneDrive", "Documents", "Clone Hero"); isDir(other) {
			game = other
		}
	}
	return filepath.Join(game, FolderName)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// CheckDir accepts only an existing local folder called Setlists, so that the
// setting cannot be used to write elsewhere. It returns an error code.
func CheckDir(path string) string {
	switch {
	case !filepath.IsAbs(path):
		return "setlists_path_relative"
	case strings.HasPrefix(filepath.ToSlash(path), "//"): // network and device paths
		return "setlists_path_network"
	case !strings.EqualFold(filepath.Base(path), FolderName):
		return "setlists_path_name"
	case !isDir(path):
		return "setlists_path_missing"
	}
	return ""
}

// Status says whether files can be kept in dir. A folder not yet made where
// Clone Hero's own is there counts as usable.
func Status(dir string) Folder { return ready(dir, false) }

// ready is Status, making the folder first if make is set.
func ready(dir string, make bool) Folder {
	switch {
	case dir == "":
		return FolderMissing
	case isDir(dir):
		return FolderOK
	case !isDir(filepath.Dir(dir)):
		return FolderMissing
	case !make:
		return FolderOK
	case os.Mkdir(dir, 0o755) != nil:
		return FolderUnwritable
	}
	return FolderOK
}
