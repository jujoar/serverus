package server

import (
	"crypto/ecdh"
	"crypto/subtle"
	"errors"
	"slices"
	"sync"
	"time"

	"serverus/internal/db"
	"serverus/internal/mesh"
)

const (
	joinTTL         = 10 * time.Minute
	revealTTL       = time.Minute // to reveal a committed key
	maxJoinRequests = 20
	joinCommitted   = "committed" // not yet revealed, and unknown to admins
)

var (
	errJoinFull      = errors.New("too many pending join requests, try again later")
	errJoinDuplicate = errors.New("join request already exists")
	errJoinUnknown   = errors.New("join request not found or expired")
	errJoinReviewed  = errors.New("join request already reviewed")
	errJoinMismatch  = errors.New("public key does not match the commitment")
	errJoinToken     = errors.New("not allowed to cancel this join request")
)

// inboundJoin is a device asking to join. It lives in memory only.
type inboundJoin struct {
	ID               string    `json:"id"`
	NodeName         string    `json:"node_name"`
	SyncMode         string    `json:"sync_mode"`
	RemoteAddr       string    `json:"remote_addr"`
	VerificationCode string    `json:"verification_code"`
	CreatedAt        time.Time `json:"created_at"`
	ExpiresAt        time.Time `json:"expires_at"`

	status           string           // joinCommitted or db.Request*
	commitment       []byte           // of the joining side's key
	key              *ecdh.PrivateKey // ours, until the reveal
	cancelToken      string
	secret           []byte // wiped once reviewed
	encrypted, nonce []byte // the sealed Join Code, once approved
}

type joinStore struct {
	mu       sync.Mutex
	requests map[string]*inboundJoin
	now      func() time.Time // replaced in tests
}

func newJoinStore() *joinStore {
	return &joinStore{requests: map[string]*inboundJoin{}, now: time.Now}
}

// lock locks the store and drops what has expired.
func (s *joinStore) lock() {
	s.mu.Lock()
	now := s.now()
	for id, j := range s.requests {
		if !now.Before(j.ExpiresAt) {
			s.drop(id)
		}
	}
}

func (s *joinStore) drop(id string) {
	clear(s.requests[id].secret)
	delete(s.requests, id)
}

// add holds a committed request and returns when it expires once revealed.
func (s *joinStore) add(j inboundJoin) (time.Time, error) {
	s.lock()
	defer s.mu.Unlock()
	if s.requests[j.ID] != nil {
		return time.Time{}, errJoinDuplicate
	}
	if len(s.requests) >= maxJoinRequests {
		return time.Time{}, errJoinFull
	}
	j.status, j.CreatedAt = joinCommitted, s.now().UTC()
	j.ExpiresAt = j.CreatedAt.Add(revealTTL)
	s.requests[j.ID] = &j
	return j.CreatedAt.Add(joinTTL), nil
}

// reveal checks the joining side's key against its commitment and only then
// derives the code and queues the request. A wrong key discards the request.
func (s *joinStore) reveal(id string, pub, nonce []byte) (inboundJoin, error) {
	s.lock()
	defer s.mu.Unlock()
	j := s.requests[id]
	switch {
	case j == nil:
		return inboundJoin{}, errJoinUnknown
	case j.status != joinCommitted:
		return inboundJoin{}, errJoinReviewed
	case !mesh.VerifyCommitment(j.commitment, pub, nonce):
		s.drop(id)
		return inboundJoin{}, errJoinMismatch
	}
	secret, err := mesh.ComputeSharedSecret(j.key, pub)
	if err != nil {
		s.drop(id)
		return inboundJoin{}, errJoinMismatch
	}
	j.secret, j.key, j.status = secret, nil, db.RequestPending
	j.VerificationCode, j.cancelToken = mesh.DeriveVerificationCode(secret, id), mesh.CancelToken(secret, id)
	j.ExpiresAt = j.CreatedAt.Add(joinTTL)
	return *j, nil
}

// cancel removes a request on behalf of the device that made it.
func (s *joinStore) cancel(id, token string) error {
	s.lock()
	defer s.mu.Unlock()
	j := s.requests[id]
	switch {
	case j == nil:
		return errJoinUnknown
	case j.cancelToken == "" || subtle.ConstantTimeCompare([]byte(j.cancelToken), []byte(token)) != 1:
		return errJoinToken
	}
	s.drop(id)
	return nil
}

// pending returns the requests awaiting an admin, oldest first.
func (s *joinStore) pending() []inboundJoin {
	s.lock()
	defer s.mu.Unlock()
	list := []inboundJoin{}
	for _, j := range s.requests {
		if j.status == db.RequestPending {
			c := *j
			c.secret = nil
			list = append(list, c)
		}
	}
	slices.SortFunc(list, func(a, b inboundJoin) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return list
}

// collect returns a request's outcome. A decided one is handed out only once.
func (s *joinStore) collect(id string) (status string, encrypted, nonce []byte, ok bool) {
	s.lock()
	defer s.mu.Unlock()
	j := s.requests[id]
	if j == nil || j.status == joinCommitted {
		return "", nil, nil, false
	}
	if j.status != db.RequestPending {
		s.drop(id)
	}
	return j.status, j.encrypted, j.nonce, true
}

// review decides a pending request: an empty joinCode denies it.
func (s *joinStore) review(id, joinCode string) error {
	s.lock()
	defer s.mu.Unlock()
	j := s.requests[id]
	switch {
	case j == nil || j.status == joinCommitted:
		return errJoinUnknown
	case j.status != db.RequestPending:
		return errJoinReviewed
	}
	status := db.RequestDenied
	if joinCode != "" {
		var err error
		if j.encrypted, j.nonce, err = mesh.EncryptJoinCode(j.secret, id, joinCode); err != nil {
			return err
		}
		status = db.RequestApproved
	}
	clear(j.secret)
	j.secret, j.status = nil, status
	return nil
}
