package downcharter

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"

	"serverus/internal/sng"
)

// sngFile is a .sng that can be rewritten: its files tile the data section.
type sngFile struct {
	*sng.Package
	r io.ReaderAt
}

// openSng is sng.Open, refusing any layout that repack would not reproduce.
func openSng(r io.ReaderAt, size int64) (*sngFile, error) {
	pkg, err := sng.Open(r, size)
	if errors.Is(err, sng.ErrUnsupported) {
		return nil, fmt.Errorf("%w: %w", ErrUnsupported, err)
	}
	if err != nil {
		return nil, err
	}
	if pkg.DataLen != size-pkg.DataStart {
		return nil, fmt.Errorf("%w: .sng data length does not match the file", ErrUnsupported)
	}
	f := &sngFile{pkg, r}
	next := pkg.DataStart
	for _, e := range f.byOffset() {
		if e.Offset != next {
			return nil, fmt.Errorf("%w: overlap or gap in .sng data", ErrUnsupported)
		}
		next += e.Size
	}
	if next != size {
		return nil, fmt.Errorf("%w: unexpected bytes after .sng files", ErrUnsupported)
	}
	return f, nil
}

func (f *sngFile) byOffset() []sng.Entry {
	s := slices.Clone(f.Entries)
	slices.SortStableFunc(s, func(a, b sng.Entry) int {
		return cmp.Or(cmp.Compare(a.Offset, b.Offset), cmp.Compare(a.Size, b.Size))
	})
	return s
}

// readFile returns the unmasked content of a notes entry.
func (f *sngFile) readFile(e sng.Entry) ([]byte, error) {
	if e.Size > maxNotesSize {
		return nil, fmt.Errorf("%w: %s exceeds 16 MiB", ErrUnsupported, e.Name)
	}
	b := make([]byte, e.Size)
	if _, err := f.File(f.r, e).ReadAt(b, 0); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

// repack writes the package to w with the given files replaced. Header,
// metadata and the stored bytes of every other file are copied unchanged.
func (f *sngFile) repack(w io.Writer, files map[string][]byte) error {
	index := bytes.Clone(f.Index)
	order := f.byOffset()
	offset := f.DataStart
	for _, e := range order {
		size := e.Size
		if data, ok := files[e.Name]; ok {
			size = int64(len(data))
		}
		binary.LittleEndian.PutUint64(index[e.Field:], uint64(size))
		binary.LittleEndian.PutUint64(index[e.Field+8:], uint64(offset))
		offset += size
	}
	if _, err := io.Copy(w, io.NewSectionReader(f.r, 0, f.IndexStart+8)); err != nil {
		return err
	}
	if _, err := w.Write(binary.LittleEndian.AppendUint64(index, uint64(offset-f.DataStart))); err != nil {
		return err
	}
	for _, e := range order {
		if data, ok := files[e.Name]; ok {
			masked := bytes.Clone(data)
			f.Key.XOR(masked, 0)
			if _, err := w.Write(masked); err != nil {
				return err
			}
		} else if _, err := io.CopyN(w, io.NewSectionReader(f.r, e.Offset, e.Size), e.Size); err != nil {
			return err
		}
	}
	return nil
}
