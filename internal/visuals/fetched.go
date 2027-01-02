package visuals

import (
	"archive/zip"
	"bytes"
	"io"
	"path"
	"slices"
	"strings"

	"serverus/internal/diskspace"
)

// Bounds of an archive of highways or backgrounds.
const (
	maxVisualFiles = 5000
	maxVisualBytes = 32 << 30
)

// SniffExt is the extension a downloaded file's first bytes ask for, for a host
// that names it without one; "" if unknown.
func SniffExt(head []byte) string {
	starts := func(at int, magic string) bool {
		return len(head) >= at+len(magic) && bytes.Equal(head[at:at+len(magic)], []byte(magic))
	}
	switch {
	case starts(0, "PK\x03\x04"):
		return ".zip"
	case starts(0, "\x89PNG"):
		return ".png"
	case starts(0, "\xff\xd8\xff"):
		return ".jpg"
	case starts(0, "RIFF") && starts(8, "WEBP"):
		return ".webp"
	case starts(0, "RIFF") && starts(8, "AVI "):
		return ".avi"
	case starts(0, "\x1a\x45\xdf\xa3"):
		return ".webm"
	case starts(4, "ftyp"):
		return ".mp4"
	case starts(0, "OggS"):
		return ".ogv"
	case starts(0, "\x00\x00\x01\xba"):
		return ".mpeg"
	}
	return ""
}

// CategoryFor is where a file of a highway or background download goes: false
// if it is not one.
func CategoryFor(highway bool, name string) (Category, bool) {
	c := Highways
	if !highway {
		c = ImageBackgrounds
		if Kind(name) == KindVideo {
			c = VideoBackgrounds
		}
	}
	return c, Allowed(c, name)
}

// SaveZip adds the highways, or the backgrounds, an archive holds, and nothing
// else of it; one unsafe path refuses all of it. A video highway is named after
// its folder. It returns how many files were added: ErrType if none.
func SaveZip(root string, highway bool, zr *zip.Reader) (added int, err error) {
	if len(zr.File) > maxVisualFiles {
		return 0, ErrZipTooBig
	}
	type file struct {
		entry    *zip.File
		name     string
		category Category
	}
	var files []file
	var total uint64
	for _, f := range zr.File {
		p, err := entryPath(f.Name)
		if err != nil {
			return 0, err
		}
		parts := strings.Split(p, "/")
		name := parts[len(parts)-1]
		hidden := slices.ContainsFunc(parts, func(part string) bool {
			return part == macMetadata || strings.HasPrefix(part, ".")
		})
		if !f.Mode().IsRegular() || hidden || f.UncompressedSize64 == 0 {
			continue
		}
		if highway && len(parts) > 1 && strings.EqualFold(strings.TrimSuffix(name, path.Ext(name)), highwayStem) {
			name = parts[len(parts)-2] + path.Ext(name)
		}
		category, ok := CategoryFor(highway, name)
		if !ok {
			continue
		}
		if f.UncompressedSize64 > maxVisualBytes || total+f.UncompressedSize64 > maxVisualBytes {
			return 0, ErrZipTooBig
		}
		total += f.UncompressedSize64
		files = append(files, file{f, name, category})
	}
	if len(files) == 0 {
		return 0, ErrType
	}
	if err := diskspace.CheckSpace(root, total); diskspace.IsDiskFull(err) {
		return 0, err
	}
	for _, f := range files {
		r, err := f.entry.Open()
		if err != nil {
			return added, err
		}
		_, err = Save(root, f.category, f.name, io.LimitReader(r, int64(f.entry.UncompressedSize64)))
		r.Close()
		if err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}
