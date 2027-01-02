package visuals

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Peers copy visuals in two groups, the light images and the heavy videos. What
// is in neither, such as a video highway Clone Hero does not play, stays put.

// IsSyncImage reports whether an item is a highway or background image.
func IsSyncImage(c Category, id string) bool {
	return (c == Highways || c == ImageBackgrounds) && !strings.Contains(id, idSeparator) &&
		Allowed(c, id) && Kind(id) == KindImage
}

// IsSyncVideo reports whether an item is a video background or the
// highway.webm of a video highway.
func IsSyncVideo(c Category, id string) bool {
	if _, file, ok := strings.Cut(id, idSeparator); ok {
		return c == Highways && highwayFile(file) && ext(file) == ".webm"
	}
	return c == VideoBackgrounds && Allowed(c, id)
}

// maxNameBytes keeps a name from a peer clear of the limits of a file system.
const maxNameBytes = 240

// portable reports whether a name from elsewhere makes the very same file here.
func portable(name string) bool {
	return plain(name) && utf8.ValidString(name) && len(name) <= maxNameBytes &&
		!strings.ContainsAny(name, `<>"?*`) && strings.TrimRight(name, " .") == name
}

// Dirs are the folders below root that hold the items of c.
func Dirs(root string, c Category) []string {
	dirs := []string{filepath.Join(root, folders[c])}
	if c == Highways {
		dirs = append(dirs, filepath.Join(root, videoHighways))
	}
	return dirs
}

// Target is where the item id of a category belongs below root, whether it is
// there or not. It is ErrUnsafe for an ID that could be any other place.
func Target(root string, c Category, id string) (string, error) {
	if root == "" || folders[c] == "" {
		return "", ErrUnsafe
	}
	folder, file, nested := strings.Cut(id, idSeparator)
	if !nested {
		if !portable(id) || !Allowed(c, id) {
			return "", ErrUnsafe
		}
		return filepath.Join(root, folders[c], id), nil
	}
	if c != Highways || !portable(folder) || !portable(file) || !highwayFile(file) {
		return "", ErrUnsafe
	}
	dir := filepath.Join(root, videoHighways, folder)
	// A link of that name would lead out of the Custom folder.
	switch info, err := os.Lstat(dir); {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return "", err
	case !info.IsDir():
		return "", ErrUnsafe
	}
	return filepath.Join(dir, file), nil
}

// Place moves tmp to target, which is fs.ErrExist if something is there: nothing
// is ever replaced.
func Place(tmp, target string) error {
	// Reserved first, so that the rename cannot replace a file that appeared.
	reserved, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	reserved.Close()
	if err := os.Rename(tmp, target); err != nil {
		os.Remove(target)
		return err
	}
	return nil
}
