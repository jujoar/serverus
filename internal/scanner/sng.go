package scanner

import (
	"io"
	"io/fs"
	"strings"

	"serverus/internal/sngmeta"
)

// readSng returns the header metadata of a .sng without tags or outer spaces.
// An unreadable header yields no metadata, so one bad file never fails a scan.
func readSng(fsys fs.FS, name string) map[string]string {
	f, err := fsys.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	r, ok := f.(io.ReaderAt)
	if !ok {
		return nil
	}
	meta, err := sngmeta.Read(r)
	if err != nil {
		return nil
	}
	for k, v := range meta {
		meta[k] = strings.TrimSpace(sngmeta.StripTags(v))
	}
	return meta
}
