package main

import (
	"encoding/binary"
	"unicode/utf16"
)

const (
	rtIcon      = 3
	rtGroupIcon = 14
	rtVersion   = 16
	langEnUS    = 0x0409
)

var le = binary.LittleEndian

// resource is one leaf of the PE resource tree.
type resource struct {
	kind, id uint32
	data     []byte
}

func align(b []byte, n int) []byte {
	for len(b)%n != 0 {
		b = append(b, 0)
	}
	return b
}

// directory appends an IMAGE_RESOURCE_DIRECTORY with the given (id, offset) entries.
func directory(b []byte, entries [][2]uint32) []byte {
	b = append(b, make([]byte, 14)...)
	b = le.AppendUint16(b, uint16(len(entries)))
	for _, e := range entries {
		b = le.AppendUint32(le.AppendUint32(b, e[0]), e[1])
	}
	return b
}

// section builds the .rsrc contents (type, then id, then language) and the
// offsets of the fields that the linker must relocate. res is sorted by kind, id.
func section(res []resource) (b []byte, relocs []uint32) {
	const subdir = 1 << 31
	var kinds []uint32
	count := map[uint32]int{}
	for _, r := range res {
		if count[r.kind] == 0 {
			kinds = append(kinds, r.kind)
		}
		count[r.kind]++
	}
	size := func(entries int) int { return 16 + 8*entries }

	next := size(len(kinds)) // offset of the first per-type directory
	var root [][2]uint32
	for _, k := range kinds {
		root = append(root, [2]uint32{k, subdir | uint32(next)})
		next += size(count[k])
	}
	b = directory(b, root)
	i := 0
	for _, k := range kinds {
		var names [][2]uint32
		for range count[k] {
			names = append(names, [2]uint32{res[i].id, subdir | uint32(next+i*size(1))})
			i++
		}
		b = directory(b, names)
	}
	dataEntries := next + len(res)*size(1)
	for i := range res {
		b = directory(b, [][2]uint32{{langEnUS, uint32(dataEntries + 16*i)}})
	}
	offset := dataEntries + 16*len(res)
	for _, r := range res {
		offset = (offset + 7) &^ 7
		relocs = append(relocs, uint32(len(b)))
		b = le.AppendUint32(b, uint32(offset))
		b = le.AppendUint32(b, uint32(len(r.data)))
		b = append(b, make([]byte, 8)...)
		offset += len(r.data)
	}
	for _, r := range res {
		b = append(align(b, 8), r.data...)
	}
	return align(b, 8), relocs
}

// coff wraps the resources in an amd64 object file that the Go linker accepts.
func coff(res []resource) []byte {
	const headers = 20 + 40
	data, relocs := section(res)
	relocAt := headers + len(data)
	symbolsAt := relocAt + 10*len(relocs)

	b := le.AppendUint16(nil, 0x8664) // IMAGE_FILE_MACHINE_AMD64
	b = le.AppendUint16(b, 1)         // sections
	b = le.AppendUint32(b, 0)         // timestamp: zero keeps the build reproducible
	b = le.AppendUint32(b, uint32(symbolsAt))
	b = le.AppendUint32(b, 1) // symbols
	b = le.AppendUint32(b, 0) // no optional header, no flags

	b = append(b, ".rsrc\x00\x00\x00"...)
	b = append(b, make([]byte, 8)...) // virtual size and address
	b = le.AppendUint32(b, uint32(len(data)))
	b = le.AppendUint32(b, headers)
	b = le.AppendUint32(b, uint32(relocAt))
	b = le.AppendUint32(b, 0) // line numbers
	b = le.AppendUint16(b, uint16(len(relocs)))
	b = le.AppendUint16(b, 0)
	b = le.AppendUint32(b, 0x40000040) // initialized data, readable

	b = append(b, data...)
	for _, at := range relocs {
		b = le.AppendUint32(b, at)
		b = le.AppendUint32(b, 0) // symbol index
		b = le.AppendUint16(b, 3) // IMAGE_REL_AMD64_ADDR32NB
	}
	b = append(b, ".rsrc\x00\x00\x00"...)
	b = le.AppendUint32(b, 0)    // value
	b = le.AppendUint16(b, 1)    // section number
	b = le.AppendUint16(b, 0)    // type
	b = append(b, 3, 0)          // static, no auxiliary records
	return le.AppendUint32(b, 4) // empty string table
}

func wide(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s + "\x00")) {
		b = le.AppendUint16(b, u)
	}
	return b
}

// node is one block of VS_VERSION_INFO; valueLen is in characters for text.
func node(key string, text bool, value []byte, valueLen int, children ...[]byte) []byte {
	b := make([]byte, 6)
	le.PutUint16(b[2:], uint16(valueLen))
	if text {
		le.PutUint16(b[4:], 1)
	}
	b = append(align(append(b, wide(key)...), 4), value...)
	for _, c := range children {
		b = append(align(b, 4), c...)
	}
	le.PutUint16(b, uint16(len(b)))
	return b
}

// versionInfo builds VS_VERSION_INFO for a file and product version v.
func versionInfo(v [4]uint16, strs [][2]string) []byte {
	ms := uint32(v[0])<<16 | uint32(v[1])
	ls := uint32(v[2])<<16 | uint32(v[3])
	var fixed []byte
	// signature, structure version, file, product, flags, OS, application, unused
	for _, n := range []uint32{0xFEEF04BD, 0x10000, ms, ls, ms, ls, 0x3f, 0, 0x40004, 1, 0, 0, 0} {
		fixed = le.AppendUint32(fixed, n)
	}
	var table [][]byte
	for _, s := range strs {
		value := wide(s[1])
		table = append(table, node(s[0], true, value, len(value)/2))
	}
	translation := le.AppendUint16(le.AppendUint16(nil, langEnUS), 1200) // Unicode
	return node("VS_VERSION_INFO", false, fixed, len(fixed),
		node("StringFileInfo", true, nil, 0, node("040904b0", true, nil, 0, table...)),
		node("VarFileInfo", true, nil, 0, node("Translation", false, translation, len(translation))))
}
