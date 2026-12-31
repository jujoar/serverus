// Package songini reads and edits song.ini files. An edit changes only the lines
// of the settings it names: every other line, comment and unknown key stays
// byte for byte.
package songini

import (
	"bytes"
	"encoding/binary"
	"slices"
	"strings"
	"unicode/utf16"
)

const bom = "\ufeff"

// File is a parsed song.ini.
type File struct {
	lines []string         // each with its line ending
	order binary.ByteOrder // non-nil for UTF-16
	bom   bool             // a UTF-8 byte order mark
}

// Decode returns the text of data, which may be UTF-16 with a byte order mark,
// as some charting tools write. A UTF-8 mark is removed.
func Decode(data []byte) string { return text(Parse(data).lines) }

func text(lines []string) string { return strings.Join(lines, "") }

// Parse never fails: what is not a setting is kept as it is.
func Parse(data []byte) *File {
	f := &File{}
	var content string
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		f.order = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		f.order = binary.BigEndian
	}
	if f.order != nil {
		units := make([]uint16, (len(data)-2)/2)
		for i := range units {
			units[i] = f.order.Uint16(data[2+2*i:])
		}
		content = string(utf16.Decode(units))
	} else {
		content, f.bom = strings.CutPrefix(string(data), bom)
	}
	f.lines = strings.SplitAfter(content, "\n")
	return f
}

// Bytes is the file in its original encoding.
func (f *File) Bytes() []byte {
	content := text(f.lines)
	if f.order == nil {
		if f.bom {
			content = bom + content
		}
		return []byte(content)
	}
	out := make([]byte, 2, 2+2*len(content))
	f.order.PutUint16(out, 0xfeff)
	for _, u := range utf16.Encode([]rune(content)) {
		out = append(out, 0, 0)
		f.order.PutUint16(out[len(out)-2:], u)
	}
	return out
}

// setting splits a line into its lowercased key, the text up to the value, the
// value and the line ending; ok is false for comments, sections and the rest.
func setting(line string) (key, head, value, end string, ok bool) {
	body := strings.TrimRight(line, "\r\n")
	end = line[len(body):]
	trimmed := strings.TrimSpace(body)
	if trimmed == "" || strings.ContainsRune(";#[", rune(trimmed[0])) {
		return "", "", "", "", false
	}
	left, right, found := strings.Cut(body, "=")
	if !found {
		return "", "", "", "", false
	}
	value = strings.TrimLeft(right, " \t")
	head = body[:len(body)-len(value)]
	return strings.ToLower(strings.TrimSpace(left)), head, strings.TrimSpace(value), end, true
}

// Values returns the settings with lowercased keys; the last of a key wins.
func (f *File) Values() map[string]string {
	values := map[string]string{}
	for _, line := range f.lines {
		if key, _, value, _, ok := setting(line); ok {
			values[key] = value
		}
	}
	return values
}

// Set changes every line of key, or adds one to the [song] section. An empty
// value removes the setting. value must not hold a line break.
func (f *File) Set(key, value string) {
	found := false
	for i := 0; i < len(f.lines); i++ {
		k, head, _, end, ok := setting(f.lines[i])
		if !ok || k != key {
			continue
		}
		found = true
		if value == "" {
			f.lines = slices.Delete(f.lines, i, i+1)
			i--
			continue
		}
		f.lines[i] = head + value + end
	}
	if !found && value != "" {
		f.insert(key + " = " + value)
	}
}

// insert adds line after the last one of the [song] section, or at the end.
func (f *File) insert(line string) {
	newline := "\r\n"
	if strings.Contains(text(f.lines), "\n") && !strings.Contains(text(f.lines), "\r\n") {
		newline = "\n"
	}
	at, inSong, hasSong := 0, false, false
	for i, l := range f.lines {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "[") {
			inSong = strings.EqualFold(trimmed, "[song]")
			hasSong = hasSong || inSong
		}
		if inSong && trimmed != "" {
			at = i + 1
		}
	}
	if !hasSong {
		// Before the trailing blank lines.
		for at = len(f.lines); at > 0 && strings.TrimSpace(f.lines[at-1]) == ""; at-- {
		}
	}
	if at > 0 && !strings.HasSuffix(f.lines[at-1], "\n") {
		f.lines[at-1] += newline
	}
	f.lines = slices.Insert(f.lines, at, line+newline)
}
