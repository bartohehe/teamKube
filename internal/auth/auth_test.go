package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"
)

// testHash uses minimal parameters so the tests stay fast; Hash itself is
// tested once with the real ones.
const testHash = "$argon2id$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0$" + "QmFzZTY0IHdvdWxkIGJlIGhlcmUgYnV0IHdlIG5lZWQgYSByZWFsIGtleQ"

func realHash(t *testing.T, password string) string {
	t.Helper()
	h, err := Hash(password)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHashAndVerify(t *testing.T) {
	h := realHash(t, "zielony smok 42")
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Errorf("hash = %s", h)
	}
	if h == realHash(t, "zielony smok 42") {
		t.Error("two hashes of the same password are equal: salt is not random")
	}
	p, err := parseHash(h)
	if err != nil {
		t.Fatal(err)
	}
	if !verify(p, "zielony smok 42") {
		t.Error("correct password rejected")
	}
	if verify(p, "zielony smok 43") {
		t.Error("wrong password accepted")
	}
}

func TestParseHash(t *testing.T) {
	tests := []struct {
		name    string
		hash    string
		wantErr bool
	}{
		{name: "valid", hash: testHash},
		{name: "empty", hash: "", wantErr: true},
		{name: "argon2i", hash: strings.Replace(testHash, "argon2id", "argon2i", 1), wantErr: true},
		{name: "bcrypt", hash: "$2a$10$abcdefghijklmnopqrstuuABCDEFGHIJKLMNOPQRSTUVWXYZ01234", wantErr: true},
		{name: "old version", hash: strings.Replace(testHash, "v=19", "v=16", 1), wantErr: true},
		{name: "memory too large", hash: strings.Replace(testHash, "m=8192", "m=4194304", 1), wantErr: true},
		{name: "bad salt", hash: strings.Replace(testHash, "c2FsdHNhbHRzYWx0", "!!!", 1), wantErr: true},
		{name: "dollar signs eaten by a shell", hash: "argon2id$v=19", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateHash(tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateHash() = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalidHash) {
				t.Errorf("error %v does not wrap ErrInvalidHash", err)
			}
		})
	}
}

// fakeClock is a settable time source.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestService(t *testing.T, password string) (*Service, *fakeClock) {
	t.Helper()
	// Cheap parameters keep the many logins in these tests fast.
	salt := []byte("saltsaltsalt")
	key := argon2.IDKey([]byte(password), salt, 1, 8*1024, 1, 32)
	h := "$argon2id$v=19$m=8192,t=1,p=1$" + b64.EncodeToString(salt) + "$" + b64.EncodeToString(key)

	clock := &fakeClock{t: time.Date(2026, 11, 19, 20, 0, 0, 0, time.UTC)}
	s, err := New(h, clock.now)
	if err != nil {
		t.Fatal(err)
	}
	return s, clock
}

func TestLoginAndSessions(t *testing.T) {
	s, clock := newTestService(t, "hasło")

	if _, err := s.Login("10.0.0.2", "zle"); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	token, err := s.Login("10.0.0.2", "hasło")
	if err != nil || token == "" {
		t.Fatalf("Login() = %q, %v", token, err)
	}
	if !s.Valid(token) {
		t.Error("fresh session invalid")
	}
	if s.Valid("forged") || s.Valid("") {
		t.Error("unknown token accepted")
	}

	// Activity keeps the session alive past the idle timeout...
	for range 3 {
		clock.advance(IdleTimeout - time.Minute)
		if !s.Valid(token) {
			t.Fatal("active session expired")
		}
	}
	// ...but not past the maximum age.
	clock.advance(MaxAge)
	if s.Valid(token) {
		t.Error("session outlived MaxAge")
	}

	token, _ = s.Login("10.0.0.2", "hasło")
	clock.advance(IdleTimeout + time.Second)
	if s.Valid(token) {
		t.Error("idle session still valid")
	}

	token, _ = s.Login("10.0.0.2", "hasło")
	s.Logout(token)
	if s.Valid(token) {
		t.Error("session valid after logout")
	}
}

func TestLoginLimit(t *testing.T) {
	s, clock := newTestService(t, "hasło")
	const addr = "203.0.113.9"

	for i := range MaxFailures {
		if _, err := s.Login(addr, "zgaduję"); !errors.Is(err, ErrBadPassword) {
			t.Fatalf("attempt %d: %v", i, err)
		}
		clock.advance(time.Minute)
	}

	// Blocked, even with the right password.
	_, err := s.Login(addr, "hasło")
	var tooMany *TooManyAttemptsError
	if !errors.As(err, &tooMany) {
		t.Fatalf("after %d failures: %v", MaxFailures, err)
	}
	if want := FailureWindow - MaxFailures*time.Minute; tooMany.RetryAfter != want {
		t.Errorf("RetryAfter = %s, want %s", tooMany.RetryAfter, want)
	}

	// Another address is not affected.
	if _, err := s.Login("10.0.0.2", "hasło"); err != nil {
		t.Errorf("other address: %v", err)
	}

	// Once the oldest failure leaves the window, one more try is allowed.
	clock.advance(tooMany.RetryAfter)
	if _, err := s.Login(addr, "hasło"); err != nil {
		t.Errorf("after waiting: %v", err)
	}
	// A success clears the record.
	if ok, _ := s.limiter.allow(addr, clock.now()); !ok {
		t.Error("failures not cleared after success")
	}
}
