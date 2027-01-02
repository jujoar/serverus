package visuals

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"serverus/internal/scanner"
)

var (
	// ErrType means a file the category or song does not take.
	ErrType = errors.New("unsupported file type")
	// ErrEmpty means an upload of no bytes.
	ErrEmpty = errors.New("the file is empty")
)

const maxStem = 120 // runes, well clear of Windows' path limit

// CleanName makes a file name that is safe to create on Windows out of one that
// a client or an archive sent.
func CleanName(name string) string {
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, name)
	extension := filepath.Ext(name)
	stem := strings.Trim(strings.TrimSuffix(name, extension), " .")
	if runes := []rune(stem); len(runes) > maxStem {
		stem = strings.TrimRight(string(runes[:maxStem]), " .")
	}
	if stem == "" {
		stem = "visual"
	}
	if !filepath.IsLocal(stem + extension) { // a device name such as CON
		stem = "_" + stem
	}
	return stem + extension
}

// WriteTemp streams r into a new temporary file in dir, which scans ignore. The
// caller renames or removes it.
func WriteTemp(dir, kind string, r io.Reader) (path string, size int64, err error) {
	tmp, err := os.CreateTemp(dir, scanner.TempPrefix+kind+"-*")
	if err != nil {
		return "", 0, err
	}
	size, err = io.Copy(tmp, r)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err == nil && size == 0 {
		err = ErrEmpty
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", 0, err
	}
	return tmp.Name(), size, nil
}

// Sweep removes temporary files in dir that a stopped run left behind.
func Sweep(dir, kind string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err == nil && info.Mode().IsRegular() && strings.HasPrefix(e.Name(), scanner.TempPrefix+kind+"-") &&
			time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// numbered is name, or from the second try on "name (2)" and so on.
func numbered(stem, extension string, try int) string {
	if try > 1 {
		return fmt.Sprintf("%s (%d)%s", stem, try, extension)
	}
	return stem + extension
}

const maxTries = 1000

// Save adds the content of r to a category, under the name sent or, if that is
// taken, a numbered one: nothing is ever replaced. It returns the item's ID.
func Save(root string, c Category, filename string, r io.Reader) (string, error) {
	name := CleanName(filename)
	if !Allowed(c, name) {
		return "", ErrType
	}
	animated := c == Highways && Kind(name) == KindVideo
	dir := filepath.Join(root, folders[c])
	if animated {
		dir = filepath.Join(root, videoHighways)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, _, err := WriteTemp(dir, "upload", r)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp) // gone already after the rename

	extension := filepath.Ext(name)
	stem := strings.TrimSuffix(name, extension)
	for try := 1; try <= maxTries; try++ {
		free := numbered(stem, extension, try)
		if animated {
			folder := numbered(stem, "", try)
			file := highwayStem + strings.ToLower(extension)
			switch err := os.Mkdir(filepath.Join(dir, folder), 0o755); {
			case errors.Is(err, fs.ErrExist):
				continue
			case err != nil:
				return "", err
			}
			if err := os.Rename(tmp, filepath.Join(dir, folder, file)); err != nil {
				os.Remove(filepath.Join(dir, folder))
				return "", err
			}
			return folder + idSeparator + file, nil
		}
		// Reserved first, so that the rename cannot replace a file that appeared.
		reserved, err := os.OpenFile(filepath.Join(dir, free), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		reserved.Close()
		if err := os.Rename(tmp, reserved.Name()); err != nil {
			os.Remove(reserved.Name())
			return "", err
		}
		return free, nil
	}
	return "", fmt.Errorf("no free name for %q", name)
}
