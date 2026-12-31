package doctor

import (
	"errors"
	"io"
	"os"
	"path"

	"serverus/internal/sng"
	"serverus/internal/sngmeta"
)

// inspectSng looks into a .sng. One laid out in a way Serverus does not know is
// not called broken: the game may well read it.
func inspectSng(s *Song, full string) {
	s.Title = path.Base(s.Path)
	f, err := os.Open(full)
	if err != nil {
		s.Reasons = []string{Unreadable}
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		s.Reasons = []string{Unreadable}
		return
	}
	s.Size = info.Size()
	tags, metaErr := sngmeta.Read(f)
	pkg, err := sng.Open(f, info.Size())
	unsupported := errors.Is(err, sng.ErrUnsupported)
	if metaErr != nil || (err != nil && !unsupported) {
		s.Reasons = []string{CorruptSng}
		return
	}
	var c content
	if !unsupported {
		for _, e := range pkg.Entries {
			err := c.add(e.Name, e.Size, func() ([]byte, error) {
				return io.ReadAll(io.LimitReader(pkg.File(f, e), maxNotes))
			})
			if err != nil {
				s.Reasons = []string{CorruptSng}
				return
			}
		}
	}
	describe(s, c, tags)
	if !unsupported {
		need(s, c, tags)
	}
}
