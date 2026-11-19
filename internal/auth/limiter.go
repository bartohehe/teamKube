package auth

import (
	"sync"
	"time"
)

// Login limits: after MaxFailures wrong passwords from one address within
// FailureWindow, that address waits until the oldest failure leaves the
// window.
const (
	MaxFailures   = 5
	FailureWindow = 15 * time.Minute
)

// limiter counts recent failed logins per client address.
//
// Behind an ingress controller every request comes from the controller's
// address, so the limit then applies to everybody together. For a
// single-user panel that is the safer choice; trusting X-Forwarded-For would
// let an attacker pick a fresh address for every guess.
type limiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
}

func newLimiter() *limiter {
	return &limiter{failures: map[string][]time.Time{}}
}

// recent drops failures older than the window. Callers hold l.mu.
func (l *limiter) recent(addr string, now time.Time) []time.Time {
	kept := l.failures[addr][:0]
	for _, t := range l.failures[addr] {
		if now.Sub(t) < FailureWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, addr)
		return nil
	}
	l.failures[addr] = kept
	return kept
}

// allow reports whether addr may try to log in now, and if not, how long
// it has to wait.
func (l *limiter) allow(addr string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.recent(addr, now)
	if len(f) < MaxFailures {
		return true, 0
	}
	return false, f[0].Add(FailureWindow).Sub(now)
}

func (l *limiter) fail(addr string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failures[addr] = append(l.recent(addr, now), now)
}

func (l *limiter) reset(addr string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, addr)
}
