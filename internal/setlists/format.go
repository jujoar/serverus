// Package setlists keeps Serverus's setlists and Clone Hero's .setlist files on
// this computer in step.
package setlists

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// A .setlist file is the magic, a uint32 count of songs and then for each song
// the byte 32, the 32 upper-case hex digits of its chart's MD5 and a uint16
// speed in percent, all little-endian. Nothing follows the last song.
const (
	magic     = "\xEA\xEC\x33\x01" // 20180202
	headerLen = len(magic) + 4
	hashLen   = 32
	entryLen  = 1 + hashLen + 2
)

// The speeds Clone Hero plays a song at, in percent.
const (
	MinSpeed     = 5
	NormalSpeed  = 100
	MaxSpeed     = 5000
	MaxEntries   = 10000 // far more than anyone keeps; bounds what is read
	maxFileBytes = headerLen + MaxEntries*entryLen
)

var (
	// ErrHeader: not a setlist, or one of a version not known.
	ErrHeader = errors.New("not a Clone Hero setlist")
	// ErrTruncated: fewer bytes than the song count calls for.
	ErrTruncated = errors.New("setlist is cut short")
	// ErrOversized: too large, or more bytes than the song count calls for.
	ErrOversized = errors.New("setlist has more data than it should")
	// ErrEntry: a song is not named by an MD5.
	ErrEntry = errors.New("setlist has a damaged entry")
)

// Entry is one song of a setlist.
type Entry struct {
	MD5   string // lower-case hex here, upper-case in the file
	Speed int    // percent
}

// ClampSpeed keeps a speed in the range Clone Hero has; 0 is normal speed.
func ClampSpeed(speed int) int {
	if speed == 0 {
		return NormalSpeed
	}
	return min(max(speed, MinSpeed), MaxSpeed)
}

// ValidMD5 reports whether s is the hex form of an MD5.
func ValidMD5(s string) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == hashLen
}

// Parse reads the songs of a .setlist file, in order.
func Parse(data []byte) ([]Entry, error) {
	if len(data) < len(magic) || string(data[:len(magic)]) != magic {
		return nil, ErrHeader
	}
	if len(data) < headerLen {
		return nil, ErrTruncated
	}
	count := binary.LittleEndian.Uint32(data[len(magic):headerLen])
	if count > MaxEntries {
		return nil, ErrOversized
	}
	switch want := headerLen + int(count)*entryLen; {
	case len(data) < want:
		return nil, ErrTruncated
	case len(data) > want:
		return nil, ErrOversized
	}
	entries := make([]Entry, count)
	for i := range entries {
		at := data[headerLen+i*entryLen:]
		hash := string(at[1 : 1+hashLen])
		if at[0] != hashLen || !ValidMD5(hash) {
			return nil, fmt.Errorf("%w: song %d", ErrEntry, i+1)
		}
		entries[i] = Entry{MD5: strings.ToLower(hash),
			Speed: ClampSpeed(int(binary.LittleEndian.Uint16(at[1+hashLen : entryLen])))}
	}
	return entries, nil
}

// Encode writes the .setlist file of entries.
func Encode(entries []Entry) ([]byte, error) {
	if len(entries) > MaxEntries {
		return nil, ErrOversized
	}
	data := make([]byte, 0, headerLen+len(entries)*entryLen)
	data = append(data, magic...)
	data = binary.LittleEndian.AppendUint32(data, uint32(len(entries)))
	for i, e := range entries {
		if !ValidMD5(e.MD5) {
			return nil, fmt.Errorf("%w: song %d", ErrEntry, i+1)
		}
		data = append(data, hashLen)
		data = append(data, strings.ToUpper(e.MD5)...)
		data = binary.LittleEndian.AppendUint16(data, uint16(ClampSpeed(e.Speed)))
	}
	return data, nil
}
