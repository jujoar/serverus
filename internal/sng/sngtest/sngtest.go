// Package sngtest builds .sng packages for tests.
package sngtest

import (
	"encoding/binary"
	"slices"

	"serverus/internal/sng"
)

// File is one file of a package.
type File struct {
	Name string
	Data []byte
}

// Build packs files and metadata, given as key and value pairs, into a .sng.
func Build(meta []string, files ...File) []byte {
	le := binary.LittleEndian
	var key sng.Key
	for i := range key {
		key[i] = byte(i*37 + 5)
	}
	var pairs []byte
	for _, s := range meta {
		pairs = append(le.AppendUint32(pairs, uint32(len(s))), s...)
	}
	out := le.AppendUint32([]byte("SNGPKG"), sng.Version)
	out = append(out, key[:]...)
	out = le.AppendUint64(out, uint64(len(pairs)+8))
	out = append(le.AppendUint64(out, uint64(len(meta)/2)), pairs...)

	indexLen := 8
	for _, f := range files {
		indexLen += 1 + len(f.Name) + 16
	}
	out = le.AppendUint64(out, uint64(indexLen))
	out = le.AppendUint64(out, uint64(len(files)))
	offset, total := len(out)+indexLen, 0
	for _, f := range files {
		out = append(append(out, byte(len(f.Name))), f.Name...)
		out = le.AppendUint64(out, uint64(len(f.Data)))
		out = le.AppendUint64(out, uint64(offset))
		offset += len(f.Data)
		total += len(f.Data)
	}
	out = le.AppendUint64(out, uint64(total))
	for _, f := range files {
		masked := slices.Clone(f.Data)
		key.XOR(masked, 0)
		out = append(out, masked...)
	}
	return out
}
