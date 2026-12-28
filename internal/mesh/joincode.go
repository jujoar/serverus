package mesh

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

const joinCodePrefix = "svrs1_"

// ErrInvalidJoinCode means a string is not a usable Join Code.
var ErrInvalidJoinCode = errors.New("invalid join code")

// JoinCode is what a node needs to join a network. It contains the network key,
// so it is as secret as the key itself.
type JoinCode struct {
	NetworkID   string `json:"network_id"`
	NetworkName string `json:"network_name"`
	NetworkKey  string `json:"network_key"`
}

// Encode returns the copyable form of the code.
func (c JoinCode) Encode() string {
	data, _ := json.Marshal(c) // a struct of strings always encodes
	return joinCodePrefix + base64.RawURLEncoding.EncodeToString(data)
}

// Decode parses and validates a Join Code, ignoring surrounding whitespace.
func Decode(raw string) (JoinCode, error) {
	body, ok := strings.CutPrefix(strings.TrimSpace(raw), joinCodePrefix)
	if !ok {
		return JoinCode{}, ErrInvalidJoinCode
	}
	data, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return JoinCode{}, ErrInvalidJoinCode
	}
	var c JoinCode
	if json.Unmarshal(data, &c) != nil || c.NetworkID == "" || c.NetworkName == "" {
		return JoinCode{}, ErrInvalidJoinCode
	}
	if _, err := DecodeKey(c.NetworkKey); err != nil {
		return JoinCode{}, ErrInvalidJoinCode
	}
	return c, nil
}
