package auth

import (
	"errors"
	"fmt"
	"time"
)

// Login errors.
var (
	ErrBadPassword = errors.New("bad password")
)

// TooManyAttemptsError means the address is blocked for RetryAfter.
type TooManyAttemptsError struct {
	RetryAfter time.Duration
}

func (e *TooManyAttemptsError) Error() string {
	return fmt.Sprintf("too many failed logins, retry in %s", e.RetryAfter.Round(time.Second))
}

// Service checks the password and manages sessions.
type Service struct {
	hash     params
	sessions *sessions
	limiter  *limiter
	now      func() time.Time
	// verifying lets one password check run at a time. Each check takes
	// 64 MiB; without this, parallel login requests could exhaust the
	// pod's memory.
	verifying chan struct{}
}

// New returns a Service for the given argon2id hash. now may be nil.
func New(passwordHash string, now func() time.Time) (*Service, error) {
	p, err := parseHash(passwordHash)
	if err != nil {
		return nil, err
	}
	if now == nil {
		now = time.Now
	}
	return &Service{
		hash:      p,
		sessions:  newSessions(),
		limiter:   newLimiter(),
		now:       now,
		verifying: make(chan struct{}, 1),
	}, nil
}

// Login checks password for a client address and returns a session token.
// It returns ErrBadPassword or *TooManyAttemptsError on failure.
func (s *Service) Login(addr, password string) (string, error) {
	if ok, wait := s.limiter.allow(addr, s.now()); !ok {
		return "", &TooManyAttemptsError{RetryAfter: wait}
	}

	s.verifying <- struct{}{}
	ok := verify(s.hash, password)
	<-s.verifying

	if !ok {
		s.limiter.fail(addr, s.now())
		return "", ErrBadPassword
	}
	s.limiter.reset(addr)
	return s.sessions.create(s.now())
}

// Valid reports whether token is a live session.
func (s *Service) Valid(token string) bool {
	return s.sessions.valid(token, s.now())
}

// Logout ends a session.
func (s *Service) Logout(token string) {
	s.sessions.delete(token)
}
