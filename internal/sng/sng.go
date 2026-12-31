// Package sng reads the header, file index and masked files of .sng song
// packages. The metadata block between them is read by package sngmeta.
package sng

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Version is the only .sng version that exists.
const Version = 1

const (
	maxIndex  = 4 << 20
	maxLength = 1 << 40
)

// ErrUnsupported marks a package that is recognized but laid out unexpectedly.
var ErrUnsupported = errors.New("unsupported .sng")

// Key is the mask stored in a package's header.
type Key [16]byte

// XOR masks or unmasks b, which starts at byte pos of a packed file.
func (k Key) XOR(b []byte, pos int64) {
	for i := range b {
		at := pos + int64(i)
		b[i] ^= k[at&15] ^ byte(at)
	}
}

// Entry is one file of a package.
type Entry struct {
	Name         string
	Size, Offset int64 // Offset is absolute
	Field        int   // position of Size in Package.Index
}

// Package is the layout of a .sng: header and metadata up to IndexStart, the
// file index up to DataStart-8, the data length, then the masked files.
type Package struct {
	Key        Key
	IndexStart int64
	DataStart  int64
	DataLen    int64  // as stored; not checked against the file's size
	Index      []byte // the index section after its length field
	Entries    []Entry
}

func readLength(r io.ReaderAt, off int64) (int64, error) {
	var b [8]byte
	if _, err := r.ReadAt(b[:], off); err != nil {
		return 0, fmt.Errorf("truncated .sng")
	}
	v := binary.LittleEndian.Uint64(b[:])
	if v > maxLength {
		return 0, fmt.Errorf("bad .sng length")
	}
	return int64(v), nil
}

// Open reads the layout of a package of size bytes. Every entry it returns lies
// within the data section; entries may still overlap or leave gaps.
func Open(r io.ReaderAt, size int64) (*Package, error) {
	var head [26]byte
	if _, err := r.ReadAt(head[:], 0); err != nil || string(head[:6]) != "SNGPKG" {
		return nil, fmt.Errorf("bad .sng header")
	}
	if v := binary.LittleEndian.Uint32(head[6:]); v != Version {
		return nil, fmt.Errorf("%w: version %d", ErrUnsupported, v)
	}
	p := &Package{Key: Key(head[10:])}
	metaLen, err := readLength(r, 26)
	if err != nil {
		return nil, err
	}
	p.IndexStart = 34 + metaLen
	indexLen, err := readLength(r, p.IndexStart)
	if err != nil || indexLen < 8 || indexLen > maxIndex || p.IndexStart+16+indexLen > size {
		return nil, fmt.Errorf("bad .sng index")
	}
	p.Index = make([]byte, indexLen)
	if _, err := r.ReadAt(p.Index, p.IndexStart+8); err != nil {
		return nil, fmt.Errorf("truncated .sng index")
	}
	p.DataStart = p.IndexStart + 16 + indexLen
	if p.DataLen, err = readLength(r, p.DataStart-8); err != nil {
		return nil, err
	}
	return p, p.readEntries(size)
}

func (p *Package) readEntries(size int64) error {
	count := binary.LittleEndian.Uint64(p.Index)
	pos := 8
	for range count {
		if pos >= len(p.Index) || pos+1+int(p.Index[pos])+16 > len(p.Index) {
			return fmt.Errorf("bad .sng index entry")
		}
		n := int(p.Index[pos])
		e := Entry{Name: string(p.Index[pos+1 : pos+1+n]), Field: pos + 1 + n}
		e.Size = int64(binary.LittleEndian.Uint64(p.Index[e.Field:]))
		e.Offset = int64(binary.LittleEndian.Uint64(p.Index[e.Field+8:]))
		if e.Size < 0 || e.Offset < p.DataStart || e.Offset > size || e.Size > size-e.Offset {
			return fmt.Errorf("bad .sng entry %q", e.Name)
		}
		p.Entries = append(p.Entries, e)
		pos = e.Field + 16
	}
	if pos != len(p.Index) {
		return fmt.Errorf("%w: unexpected bytes in the index", ErrUnsupported)
	}
	return nil
}

type unmasked struct {
	r    io.ReaderAt
	key  Key
	base int64
}

func (u unmasked) ReadAt(b []byte, off int64) (int, error) {
	n, err := u.r.ReadAt(b, u.base+off)
	u.key.XOR(b[:n], off)
	return n, err
}

// File returns the unmasked content of e, read from the package r on demand.
func (p *Package) File(r io.ReaderAt, e Entry) *io.SectionReader {
	return io.NewSectionReader(unmasked{r, p.Key, e.Offset}, 0, e.Size)
}
