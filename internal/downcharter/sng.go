package downcharter

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
)

const (
	sngVersion  = 1
	sngMaxIndex = 4 << 20
)

type sngEntry struct {
	name         string
	size, offset int64 // offset is absolute
	field        int   // position of size in the index bytes
}

// sngFile is the layout of a .sng: header and metadata up to indexStart, the
// file index up to dataStart-8, the data length, then the masked files.
type sngFile struct {
	r          io.ReaderAt
	mask       [16]byte
	indexStart int64
	dataStart  int64
	index      []byte // the index section after its length field
	entries    []sngEntry
}

func readU64(r io.ReaderAt, off int64) (int64, error) {
	var b [8]byte
	if _, err := r.ReadAt(b[:], off); err != nil {
		return 0, fmt.Errorf("truncated .sng")
	}
	v := binary.LittleEndian.Uint64(b[:])
	if v > 1<<40 {
		return 0, fmt.Errorf("bad .sng length")
	}
	return int64(v), nil
}

func openSng(r io.ReaderAt, size int64) (*sngFile, error) {
	var head [26]byte
	if _, err := r.ReadAt(head[:], 0); err != nil || string(head[:6]) != "SNGPKG" {
		return nil, fmt.Errorf("bad .sng header")
	}
	if v := binary.LittleEndian.Uint32(head[6:]); v != sngVersion {
		return nil, fmt.Errorf("%w: .sng version %d", ErrUnsupported, v)
	}
	f := &sngFile{r: r, mask: [16]byte(head[10:])}
	metaLen, err := readU64(r, 26)
	if err != nil {
		return nil, err
	}
	f.indexStart = 34 + metaLen
	indexLen, err := readU64(r, f.indexStart)
	if err != nil || indexLen < 8 || indexLen > sngMaxIndex || f.indexStart+16+indexLen > size {
		return nil, fmt.Errorf("bad .sng index")
	}
	f.index = make([]byte, indexLen)
	if _, err := r.ReadAt(f.index, f.indexStart+8); err != nil {
		return nil, fmt.Errorf("truncated .sng index")
	}
	f.dataStart = f.indexStart + 16 + indexLen
	dataLen, err := readU64(r, f.dataStart-8)
	if err != nil || dataLen != size-f.dataStart {
		return nil, fmt.Errorf("%w: .sng data length does not match the file", ErrUnsupported)
	}
	return f, f.readEntries(size)
}

// readEntries parses the index and requires the files to tile the data section.
func (f *sngFile) readEntries(size int64) error {
	count := binary.LittleEndian.Uint64(f.index)
	pos := 8
	for range count {
		if pos >= len(f.index) || pos+1+int(f.index[pos])+16 > len(f.index) {
			return fmt.Errorf("bad .sng index entry")
		}
		n := int(f.index[pos])
		e := sngEntry{name: string(f.index[pos+1 : pos+1+n]), field: pos + 1 + n}
		e.size = int64(binary.LittleEndian.Uint64(f.index[e.field:]))
		e.offset = int64(binary.LittleEndian.Uint64(f.index[e.field+8:]))
		if e.size < 0 || e.offset < f.dataStart || e.offset > size || e.size > size-e.offset {
			return fmt.Errorf("bad .sng entry %q", e.name)
		}
		f.entries = append(f.entries, e)
		pos = e.field + 16
	}
	if pos != len(f.index) {
		return fmt.Errorf("%w: unexpected bytes in .sng index", ErrUnsupported)
	}
	next := f.dataStart
	for _, e := range f.byOffset() {
		if e.offset != next {
			return fmt.Errorf("%w: overlap or gap in .sng data", ErrUnsupported)
		}
		next += e.size
	}
	if next != size {
		return fmt.Errorf("%w: unexpected bytes after .sng files", ErrUnsupported)
	}
	return nil
}

func (f *sngFile) byOffset() []sngEntry {
	s := slices.Clone(f.entries)
	slices.SortStableFunc(s, func(a, b sngEntry) int {
		return cmp.Or(cmp.Compare(a.offset, b.offset), cmp.Compare(a.size, b.size))
	})
	return s
}

// xorMask masks or unmasks a whole file in place.
func (f *sngFile) xorMask(b []byte) {
	for i := range b {
		b[i] ^= f.mask[i%16] ^ byte(i)
	}
}

// readFile returns the unmasked content of a notes entry.
func (f *sngFile) readFile(e sngEntry) ([]byte, error) {
	if e.size > maxNotesSize {
		return nil, fmt.Errorf("%w: %s exceeds 16 MiB", ErrUnsupported, e.name)
	}
	b := make([]byte, e.size)
	if _, err := f.r.ReadAt(b, e.offset); err != nil {
		return nil, err
	}
	f.xorMask(b)
	return b, nil
}

// repack writes the package to w with the given files replaced. Header,
// metadata and the stored bytes of every other file are copied unchanged.
func (f *sngFile) repack(w io.Writer, files map[string][]byte) error {
	index := bytes.Clone(f.index)
	order := f.byOffset()
	offset := f.dataStart
	for _, e := range order {
		size := e.size
		if data, ok := files[e.name]; ok {
			size = int64(len(data))
		}
		binary.LittleEndian.PutUint64(index[e.field:], uint64(size))
		binary.LittleEndian.PutUint64(index[e.field+8:], uint64(offset))
		offset += size
	}
	if _, err := io.Copy(w, io.NewSectionReader(f.r, 0, f.indexStart+8)); err != nil {
		return err
	}
	if _, err := w.Write(binary.LittleEndian.AppendUint64(index, uint64(offset-f.dataStart))); err != nil {
		return err
	}
	for _, e := range order {
		if data, ok := files[e.name]; ok {
			masked := bytes.Clone(data)
			f.xorMask(masked)
			if _, err := w.Write(masked); err != nil {
				return err
			}
		} else if _, err := io.CopyN(w, io.NewSectionReader(f.r, e.offset, e.size), e.size); err != nil {
			return err
		}
	}
	return nil
}
