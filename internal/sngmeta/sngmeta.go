// Package sngmeta reads the metadata header of .sng song packages.
package sngmeta

import (
	"encoding/binary"
	"fmt"
	"io"
	"regexp"
)

// Read parses the unmasked key/value block at the start of a .sng:
// "SNGPKG", version u32, xorMask [16], length u64, count u64, then pairs.
func Read(r io.ReaderAt) (map[string]string, error) {
	s := io.NewSectionReader(r, 0, 1<<20)
	var head struct {
		Magic         [6]byte
		Version       uint32
		Mask          [16]byte
		Length, Count uint64
	}
	if err := binary.Read(s, binary.LittleEndian, &head); err != nil || string(head.Magic[:]) != "SNGPKG" {
		return nil, fmt.Errorf("bad header")
	}
	readString := func() (string, error) {
		var n uint32
		if err := binary.Read(s, binary.LittleEndian, &n); err != nil || n > 64<<10 {
			return "", fmt.Errorf("bad metadata")
		}
		b := make([]byte, n)
		_, err := io.ReadFull(s, b)
		return string(b), err
	}
	meta := map[string]string{}
	for range min(head.Count, 256) {
		key, err := readString()
		if err != nil {
			return nil, err
		}
		if meta[key], err = readString(); err != nil {
			return nil, err
		}
	}
	return meta, nil
}

var richTags = regexp.MustCompile(`(?i)</?(color|size|b|i)\b[^>]*>`)

// StripTags removes Clone Hero rich-text tags such as <color=#f00> and <b>.
func StripTags(s string) string { return richTags.ReplaceAllString(s, "") }
