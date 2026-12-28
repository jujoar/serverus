package mesh

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Headers of a signed peer request.
const (
	HeaderNetwork   = "X-Serverus-Network"
	HeaderNode      = "X-Serverus-Node"
	HeaderTimestamp = "X-Serverus-Timestamp"
	HeaderNonce     = "X-Serverus-Nonce" // unique per request, see ReplayCache
	HeaderSignature = "X-Serverus-Signature"
)

// MaxClockSkew bounds the age of a request, and so the window for replaying it.
const MaxClockSkew = 5 * time.Minute

const maxNonceLen = 64

// Reasons VerifyRequest rejects a request.
var (
	ErrMissingHeader = errors.New("missing authentication header")
	ErrWrongNetwork  = errors.New("network mismatch")
	ErrExpired       = errors.New("timestamp outside the allowed skew")
	ErrBadSignature  = errors.New("invalid signature")
)

// SignRequest sets the authentication headers. body must be the bytes sent.
func SignRequest(req *http.Request, networkID, nodeID string, key, body []byte, now time.Time) {
	timestamp := strconv.FormatInt(now.Unix(), 10)
	req.Header.Set(HeaderNetwork, networkID)
	req.Header.Set(HeaderNode, nodeID)
	req.Header.Set(HeaderTimestamp, timestamp)
	req.Header.Set(HeaderNonce, rand.Text())
	req.Header.Set(HeaderSignature, hex.EncodeToString(signature(req, key, body)))
}

// VerifyRequest checks a signed request and returns the sender's node ID. The
// signature covers method, path with query, timestamp, node ID, nonce and body,
// but not the destination host. Callers must reject repeated nonces, and may
// reject the local node's own ID.
func VerifyRequest(req *http.Request, expectedNetworkID string, key, body []byte, now time.Time) (string, error) {
	network, nodeID := req.Header.Get(HeaderNetwork), req.Header.Get(HeaderNode)
	timestamp, sig := req.Header.Get(HeaderTimestamp), req.Header.Get(HeaderSignature)
	nonce := req.Header.Get(HeaderNonce)
	if network == "" || nodeID == "" || timestamp == "" || sig == "" ||
		nonce == "" || len(nonce) > maxNonceLen {
		return "", ErrMissingHeader
	}
	if expectedNetworkID == "" || network != expectedNetworkID {
		return "", ErrWrongNetwork
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return "", ErrExpired
	}
	if age := now.Sub(time.Unix(seconds, 0)); age > MaxClockSkew || age < -MaxClockSkew {
		return "", ErrExpired
	}
	got, err := hex.DecodeString(sig)
	if err != nil || len(key) != KeySize || !hmac.Equal(got, signature(req, key, body)) {
		return "", ErrBadSignature
	}
	return nodeID, nil
}

// SignResponse signs a peer response, bound to the nonce of the request it
// answers, so that it cannot be forged or replayed on plain HTTP.
func SignResponse(h http.Header, status int, requestNonce, nodeID string, key, body []byte) {
	h.Set(HeaderNode, nodeID)
	h.Set(HeaderSignature, hex.EncodeToString(responseSignature(status, requestNonce, nodeID, key, body)))
}

// VerifyResponse checks a signed response and returns the responder's node ID.
func VerifyResponse(h http.Header, status int, requestNonce string, key, body []byte) (string, error) {
	nodeID, sig := h.Get(HeaderNode), h.Get(HeaderSignature)
	if nodeID == "" || sig == "" || requestNonce == "" {
		return "", ErrMissingHeader
	}
	got, err := hex.DecodeString(sig)
	if err != nil || len(key) != KeySize || !hmac.Equal(got, responseSignature(status, requestNonce, nodeID, key, body)) {
		return "", ErrBadSignature
	}
	return nodeID, nil
}

func responseSignature(status int, requestNonce, nodeID string, key, body []byte) []byte {
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%d\n%s\n%s\n%x", status, requestNonce, nodeID, sha256.Sum256(body))
	return mac.Sum(nil)
}

// signature signs the request line and the signed headers. None of the fields
// can contain the newline that separates them.
func signature(req *http.Request, key, body []byte) []byte {
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s\n%s\n%s\n%s\n%s\n%x", req.Method, req.URL.RequestURI(),
		req.Header.Get(HeaderTimestamp), req.Header.Get(HeaderNode), req.Header.Get(HeaderNonce),
		sha256.Sum256(body))
	return mac.Sum(nil)
}
