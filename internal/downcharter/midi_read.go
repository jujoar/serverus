package downcharter

import (
	"encoding/binary"
	"fmt"
)

// midiEvent is one track event. raw excludes the delta time; a running-status
// event also lacks its status byte.
type midiEvent struct {
	tick    int64
	raw     []byte
	status  byte
	running bool
}

// midiChunk is a chunk with its original bytes; events is set for tracks.
type midiChunk struct {
	raw    []byte
	events []midiEvent
	name   string
}

type midiFile struct {
	res    int64
	chunks []midiChunk
	tail   []byte // trailing bytes too short to be a chunk
}

// readVLQ returns a variable-length quantity and its size, or size 0 if bad.
func readVLQ(b []byte) (int64, int) {
	var v int64
	for i := 0; i < len(b) && i < 4; i++ {
		v = v<<7 | int64(b[i]&0x7f)
		if b[i] < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}

func readMIDI(data []byte) (*midiFile, error) {
	if len(data) < 14 || string(data[:4]) != "MThd" || binary.BigEndian.Uint32(data[4:]) != 6 {
		return nil, fmt.Errorf("bad MIDI header")
	}
	format, division := binary.BigEndian.Uint16(data[8:]), binary.BigEndian.Uint16(data[12:])
	if format != 1 || division&0x8000 != 0 || division == 0 {
		return nil, fmt.Errorf("%w: need SMF format 1 with ticks per quarter", ErrUnsupported)
	}
	f := &midiFile{res: int64(division), chunks: []midiChunk{{raw: data[:14]}}}
	pos := 14
	for len(data)-pos >= 8 {
		n := binary.BigEndian.Uint32(data[pos+4:])
		if uint64(n) > uint64(len(data)-pos-8) {
			return nil, fmt.Errorf("truncated MIDI chunk")
		}
		c := midiChunk{raw: data[pos : pos+8+int(n)]}
		if string(c.raw[:4]) == "MTrk" {
			var err error
			if c.events, c.name, err = readTrack(c.raw[8:]); err != nil {
				return nil, err
			}
		}
		f.chunks = append(f.chunks, c)
		pos += 8 + int(n)
	}
	f.tail = data[pos:]
	return f, nil
}

// readTrack parses the events of a track. Running status survives meta and
// SysEx events, because some charting tools rely on that.
func readTrack(b []byte) (events []midiEvent, name string, err error) {
	bad := func() ([]midiEvent, string, error) { return nil, "", fmt.Errorf("bad MIDI track") }
	var tick int64
	var running byte
	for pos := 0; pos < len(b); {
		delta, n := readVLQ(b[pos:])
		if n == 0 || pos+n >= len(b) {
			return bad()
		}
		pos += n
		if tick += delta; tick > maxTick {
			return bad()
		}
		e := midiEvent{tick: tick, status: b[pos]}
		start, size := pos, 0
		switch {
		case e.status == 0xff || e.status == 0xf0 || e.status == 0xf7:
			head := 1
			if e.status == 0xff {
				head = 2
			}
			if pos+head >= len(b) {
				return bad()
			}
			length, n := readVLQ(b[pos+head:])
			if n == 0 || length > int64(len(b)-pos-head-n) {
				return bad()
			}
			size = head + n + int(length)
			if e.status == 0xff && b[pos+1] == 0x03 && name == "" {
				name = string(b[pos+head+n : pos+size])
			}
		case e.status >= 0xf0:
			return bad()
		default:
			if e.status < 0x80 {
				if running == 0 {
					return bad()
				}
				e.status, e.running = running, true
			} else {
				running, size = e.status, 1
			}
			size++
			if kind := e.status & 0xf0; kind != 0xc0 && kind != 0xd0 {
				size++
			}
		}
		if start+size > len(b) {
			return bad()
		}
		e.raw = b[start : start+size]
		pos = start + size
		events = append(events, e)
		if isEndOfTrack(e) {
			if pos != len(b) {
				return bad()
			}
			return events, name, nil
		}
	}
	return bad() // no End of Track
}

func isEndOfTrack(e midiEvent) bool { return e.status == 0xff && e.raw[1] == 0x2f }

// data returns the two data bytes of a channel message.
func (e midiEvent) data() (byte, byte) {
	i := 1
	if e.running {
		i = 0
	}
	if i+1 >= len(e.raw) {
		return 0, 0
	}
	return e.raw[i], e.raw[i+1]
}

// noteEdge reports a note-on or note-off.
func (e midiEvent) noteEdge() (pitch byte, on, ok bool) {
	kind := e.status & 0xf0
	if kind != 0x80 && kind != 0x90 {
		return 0, false, false
	}
	pitch, velocity := e.data()
	return pitch, kind == 0x90 && velocity > 0, true
}
