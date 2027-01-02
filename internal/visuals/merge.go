package visuals

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path"

	"serverus/internal/diskspace"
)

// Applier is what a merge needs of the library it writes into.
type Applier struct {
	TempDir string // on the songs' drive, where videos are written first
	// Folder returns the existing folder of a matched song. Nothing is ever
	// created for one that is gone.
	Folder  func(Match) (string, error)
	Discard func(string) error // removes a video that is replaced
	Lock    func() (unlock func())
	// Progress is told after each match; bytes are those extracted so far.
	Progress func(done int, bytes int64)
}

// Failure is a song a merge could not give its video.
type Failure struct {
	Title string `json:"title"`
	Err   error  `json:"-"`
	Code  string `json:"code"`
}

// Result counts what a merge did.
type Result struct {
	Added    int       `json:"added"`
	Skipped  int       `json:"skipped"` // they have a video already
	Failed   int       `json:"failed"`
	Failures []Failure `json:"failures,omitempty"` // the first few
}

const maxFailures = 20

var errZipChanged = errors.New("the archive changed since the preview")

// Apply extracts the videos of the plan into their song folders. One song that
// fails does not stop the rest; a full drive or a cancellation does.
func Apply(ctx context.Context, zr *zip.Reader, plan Plan, overwrite bool, a Applier) (Result, error) {
	entries := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		entries[f.Name] = f
	}
	var result Result
	var written int64
	for i, m := range plan.Matches {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		added, err := a.merge(entries[m.Entry], m, overwrite)
		switch {
		case err != nil:
			result.Failed++
			if len(result.Failures) < maxFailures {
				result.Failures = append(result.Failures, Failure{Title: m.Title, Err: err})
			}
			if diskspace.IsDiskFull(err) {
				return result, err
			}
		case added:
			result.Added++
			written += m.Size
		default:
			result.Skipped++
		}
		if a.Progress != nil {
			a.Progress(i+1, written)
		}
	}
	return result, nil
}

// merge gives one song its video; false if it was left as it is.
func (a Applier) merge(entry *zip.File, m Match, overwrite bool) (bool, error) {
	if entry == nil || int64(entry.UncompressedSize64) != m.Size {
		return false, errZipChanged
	}
	name, err := SongVideoName(path.Base(entry.Name))
	if err != nil {
		return false, err
	}
	dir, err := a.Folder(m)
	if err != nil {
		return false, err
	}
	// Before extracting, which may take long.
	if !overwrite && hasSongVideo(dir) {
		return false, nil
	}
	if err := diskspace.CheckSpace(a.TempDir, uint64(m.Size)); errors.Is(err, diskspace.ErrInsufficientSpace) {
		return false, err
	}
	tmp, err := extract(entry, a.TempDir)
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp) // gone already after the rename

	defer a.Lock()()
	if dir, err = a.Folder(m); err != nil { // it may have moved meanwhile
		return false, err
	}
	if !overwrite && hasSongVideo(dir) {
		return false, nil
	}
	if err := InstallSongVideo(tmp, dir, name, a.Discard); err != nil {
		return false, err
	}
	if m.StartMS != nil {
		if _, err := SetStartMS(dir, *m.StartMS); err != nil {
			return false, err
		}
	}
	return true, nil
}

func hasSongVideo(dir string) bool {
	found, err := videos(dir)
	return err == nil && len(found) > 0
}

// extract writes an entry to a temporary file, never more than it claims to be.
func extract(entry *zip.File, dir string) (string, error) {
	r, err := entry.Open()
	if err != nil {
		return "", err
	}
	defer r.Close()
	declared := int64(entry.UncompressedSize64)
	tmp, size, err := WriteTemp(dir, "video", io.LimitReader(r, declared+1))
	if err == nil && size != declared {
		os.Remove(tmp)
		return "", ErrZipTooBig
	}
	return tmp, err
}
