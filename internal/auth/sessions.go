package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"sync"
	"time"
)

// Session lifetimes: a session ends after IdleTimeout without requests, and
// in any case MaxAge after login.
const (
	IdleTimeout = 24 * time.Hour
	MaxAge      = 7 * 24 * time.Hour
)

type session struct {
	created  time.Time
	lastSeen time.Time
}

// sessions keeps active sessions in memory. A restart logs everybody out,
// which is fine for a single-user panel with one replica.
//
// The map is keyed by the SHA-256 of the token, not the token itself, so
// the cookie value never sits in memory longer than a request needs it.
type sessions struct {
	mu   sync.Mutex
	byID map[[sha256.Size]byte]*session
}

func newSessions() *sessions {
	return &sessions{byID: map[[sha256.Size]byte]*session{}}
}

// create starts a session and returns its token: 32 random bytes, so
// guessing one is out of the question.
func (s *sessions) create(now time.Time) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(now)
	s.byID[sha256.Sum256([]byte(token))] = &session{created: now, lastSeen: now}
	return token, nil
}

// valid reports whether token belongs to a live session and extends its
// idle timeout.
func (s *sessions) valid(token string, now time.Time) bool {
	if token == "" {
		return false
	}
	id := sha256.Sum256([]byte(token))
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.byID[id]
	if !ok {
		return false
	}
	if expired(sess, now) {
		delete(s.byID, id)
		return false
	}
	sess.lastSeen = now
	return true
}

func (s *sessions) delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.byID, sha256.Sum256([]byte(token)))
}

// prune drops expired sessions; called on login, so the map cannot grow
// without bound. Callers hold s.mu.
func (s *sessions) prune(now time.Time) {
	for id, sess := range s.byID {
		if expired(sess, now) {
			delete(s.byID, id)
		}
	}
}

func expired(s *session, now time.Time) bool {
	return now.Sub(s.lastSeen) > IdleTimeout || now.Sub(s.created) > MaxAge
}
