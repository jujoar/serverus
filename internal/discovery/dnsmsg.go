package discovery

import (
	"encoding/binary"
	"errors"
	"net"
	"slices"
	"strings"
)

// The part of the DNS wire format (RFC 1035, RFC 6762) an A responder needs.
const (
	typeA       = 1
	typeANY     = 255
	classIN     = 1
	topBit      = 0x8000 // of a class: "unicast reply wanted" or "cache flush"
	mdnsTTL     = 120
	legacyTTL   = 10
	maxQuestion = 32
)

var errBadName = errors.New("invalid DNS name")

// appendName encodes a dotted name, without compression.
func appendName(b []byte, name string) []byte {
	for label := range strings.SplitSeq(strings.TrimSuffix(name, "."), ".") {
		b = append(append(b, byte(len(label))), label...)
	}
	return append(b, 0)
}

// readName decodes the name at off, returning it in lower case with a final dot,
// and the offset that follows it.
func readName(msg []byte, off int) (string, int, error) {
	var name strings.Builder
	next, jumps := 0, 0
	for {
		if off >= len(msg) {
			return "", 0, errBadName
		}
		n := int(msg[off])
		switch {
		case n == 0:
			if next == 0 {
				next = off + 1
			}
			return strings.ToLower(name.String()), next, nil
		case n&0xC0 == 0xC0: // compression pointer
			if off+1 >= len(msg) || jumps >= 8 {
				return "", 0, errBadName
			}
			if next == 0 {
				next = off + 2
			}
			off, jumps = (n&0x3F)<<8|int(msg[off+1]), jumps+1
		case n > 63 || off+1+n > len(msg) || name.Len()+n > 254:
			return "", 0, errBadName
		default:
			name.Write(msg[off+1 : off+1+n])
			name.WriteByte('.')
			off += 1 + n
		}
	}
}

// mdnsReply answers the questions of query that ask for the address of one of
// names. It returns nil if there is nothing to answer, and whether the reply
// goes to the sender instead of the multicast group.
func mdnsReply(query []byte, fromPort int, ip net.IP, names []string) (reply []byte, unicast bool) {
	// Responses (QR) and other opcodes are not questions to answer.
	if len(query) < 12 || query[2]&0xF8 != 0 || ip.To4() == nil {
		return nil, false
	}
	count := int(binary.BigEndian.Uint16(query[4:]))
	if count > maxQuestion {
		return nil, false
	}
	// A plain resolver asks from another port and expects an ordinary DNS reply.
	legacy := fromPort != mdnsPort
	var asked []string
	unicast = true
	for off := 12; count > 0; count-- {
		name, next, err := readName(query, off)
		if err != nil || next+4 > len(query) {
			return nil, false
		}
		qtype, class := binary.BigEndian.Uint16(query[next:]), binary.BigEndian.Uint16(query[next+2:])
		off = next + 4
		if (qtype == typeA || qtype == typeANY) && class&^topBit == classIN &&
			slices.Contains(names, name) && !slices.Contains(asked, name) {
			asked = append(asked, name)
			unicast = unicast && class&topBit != 0
		}
	}
	if len(asked) == 0 {
		return nil, false
	}

	reply = make([]byte, 12)
	reply[2] = 0x84 // response, authoritative
	if legacy {
		copy(reply, query[:2]) // ID
		binary.BigEndian.PutUint16(reply[4:], uint16(len(asked)))
		for _, name := range asked {
			reply = append(appendName(reply, name), 0, typeA, 0, classIN)
		}
	}
	binary.BigEndian.PutUint16(reply[6:], uint16(len(asked)))
	for _, name := range asked {
		class, ttl := uint16(classIN), uint32(mdnsTTL)
		if legacy {
			ttl = legacyTTL
		} else if name != sharedName {
			class |= topBit // every node owns sharedName, so none may flush the others
		}
		reply = binary.BigEndian.AppendUint16(appendName(reply, name), typeA)
		reply = binary.BigEndian.AppendUint16(reply, class)
		reply = binary.BigEndian.AppendUint32(reply, ttl)
		reply = append(binary.BigEndian.AppendUint16(reply, 4), ip.To4()...)
	}
	return reply, legacy || unicast
}
