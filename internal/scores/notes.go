package scores

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/sng"
)

const maxNotes = 64 << 20

// The chart files, in the order YARG prefers them.
var yargCharts = []string{"notes.mid", "notes.midi", "notes.chart", "notes.txt"}

// The files Clone Hero identifies a chart by, the one a setlist names first.
var cloneHeroCharts = []string{"notes.mid", "notes.chart"}

// Hashes are what the two games call the charts of a song.
type Hashes struct {
	// MD5s is the lower-case hex MD5 of each notes file Clone Hero reads, that of
	// notes.mid first. Both are kept where a song has both, so that which one the
	// game loaded does not matter.
	MD5s []string
	// SHA1 is YARG's: the upper-case hex SHA-1 of the one chart file it reads;
	// "" if the song has none.
	SHA1 string
}

// SetlistMD5 is the one MD5 a Clone Hero setlist names the song by, or "".
func (h Hashes) SetlistMD5() string {
	if len(h.MD5s) == 0 {
		return ""
	}
	return h.MD5s[0]
}

// NotesHashes reads each chart file of a song folder or .sng at path once. A
// .sng laid out unexpectedly has no hashes.
func NotesHashes(path string, isFolder bool) (Hashes, error) {
	if isFolder {
		return folderHashes(path)
	}
	return sngHashes(path)
}

// chartFile is a file of a song that may be a chart.
type chartFile struct {
	name string // lower-case
	open func() (io.ReadCloser, error)
}

func folderHashes(dir string) (Hashes, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Hashes{}, err
	}
	var files []chartFile
	for _, e := range entries {
		// A link could lead out of the song.
		if e.Type()&fs.ModeType != 0 {
			continue
		}
		full := filepath.Join(dir, e.Name())
		files = append(files, chartFile{strings.ToLower(e.Name()),
			func() (io.ReadCloser, error) { return os.Open(full) }})
	}
	return hashCharts(files)
}

func sngHashes(path string) (Hashes, error) {
	f, err := os.Open(path)
	if err != nil {
		return Hashes{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Hashes{}, err
	}
	pkg, err := sng.Open(f, info.Size())
	if err != nil {
		return Hashes{}, err
	}
	var files []chartFile
	for _, entry := range pkg.Entries {
		files = append(files, chartFile{strings.ToLower(entry.Name),
			// Unmasked, which is what both games hash.
			func() (io.ReadCloser, error) { return io.NopCloser(pkg.File(f, entry)), nil }})
	}
	return hashCharts(files)
}

func hashCharts(files []chartFile) (Hashes, error) {
	yarg := ""
	for _, name := range yargCharts {
		if slices.ContainsFunc(files, func(f chartFile) bool { return f.name == name }) {
			yarg = name
			break
		}
	}
	out := Hashes{MD5s: []string{}}
	md5s := map[string]string{} // by file name
	for _, file := range files {
		if file.name != yarg && !slices.Contains(cloneHeroCharts, file.name) {
			continue
		}
		sum, sha, err := hash(file.open)
		if err != nil {
			return Hashes{}, err
		}
		if slices.Contains(cloneHeroCharts, file.name) {
			md5s[file.name] = sum
		}
		if file.name == yarg {
			out.SHA1 = sha
		}
	}
	for _, name := range cloneHeroCharts {
		if sum, ok := md5s[name]; ok {
			out.MD5s = append(out.MD5s, sum)
		}
	}
	return out, nil
}

// hash returns the MD5 and the SHA-1 of a file, read once.
func hash(open func() (io.ReadCloser, error)) (string, string, error) {
	r, err := open()
	if err != nil {
		return "", "", err
	}
	defer r.Close()
	m, s := md5.New(), sha1.New()
	if _, err := io.Copy(io.MultiWriter(m, s), io.LimitReader(r, maxNotes)); err != nil {
		return "", "", err
	}
	return hex.EncodeToString(m.Sum(nil)), strings.ToUpper(hex.EncodeToString(s.Sum(nil))), nil
}
