package archive

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"serverus/internal/sngmeta"
)

var (
	illegalChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reservedName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`)
	placeMu      sync.Mutex // makes "pick a free name, then rename" one step
)

const maxName = 120

// SafeName turns any text into a name Windows accepts for a file or folder.
func SafeName(name, fallback string) string {
	name = illegalChars.ReplaceAllString(sngmeta.StripTags(strings.ToValidUTF8(name, "_")), "_")
	if runes := []rune(name); len(runes) > maxName {
		name = string(runes[:maxName])
	}
	// A leading dot would also hide it from the library scan.
	if name = strings.Trim(name, " ."); name == "" {
		name = fallback
	}
	if reservedName.MatchString(name) {
		name = "_" + name
	}
	return name
}

// SongName builds "Artist - Title (Charter)" from a chart's metadata.
func SongName(meta map[string]string, fallback string) string {
	name := fallback
	if meta["name"] != "" {
		name = meta["name"]
		if meta["artist"] != "" {
			name = meta["artist"] + " - " + name
		}
		if meta["charter"] != "" {
			name += " (" + meta["charter"] + ")"
		}
	}
	return SafeName(name, fallback)
}

// Place renames src into dir as name+ext, adding " (2)" and so on rather than
// replacing anything, and returns where it went.
func Place(src, dir, name, ext string) (string, error) {
	placeMu.Lock()
	defer placeMu.Unlock()
	path := filepath.Join(dir, name+ext)
	for i := 2; ; i++ {
		if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
			break
		} else if err != nil {
			return "", err
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", name, i, ext))
	}
	return path, os.Rename(src, path)
}
