// Package auth protects the panel with a single password: an argon2id hash
// from the environment, server-side sessions in memory, and a limit on
// failed login attempts.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameters for new hashes. argon2id is memory-hard: every guess costs
// 64 MiB of RAM and a few hundred milliseconds of CPU, which makes offline
// guessing of a leaked hash expensive. (OWASP's minimum is 19 MiB, t=2.)
const (
	hashMemoryKiB = 64 * 1024
	hashTime      = 3
	hashThreads   = 2
	hashKeyLen    = 32
	hashSaltLen   = 16
)

// ErrInvalidHash means the configured hash is not a valid argon2id string.
var ErrInvalidHash = errors.New("invalid argon2id hash")

// b64 is the encoding of the PHC string format: standard alphabet, no padding.
var b64 = base64.RawStdEncoding

// Hash returns a new argon2id hash of password in the PHC string format:
//
//	$argon2id$v=19$m=65536,t=3,p=2$<salt>$<key>
//
// The same format is produced by the reference argon2 tool and most
// libraries, so a hash made elsewhere works too.
func Hash(password string) (string, error) {
	salt := make([]byte, hashSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, hashTime, hashMemoryKiB, hashThreads, hashKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, hashMemoryKiB, hashTime, hashThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// params is a parsed hash.
type params struct {
	memory  uint32
	time    uint32
	threads uint8
	salt    []byte
	key     []byte
}

// parseHash reads a PHC argon2id string. It checks the memory cost too: a
// hash asking for gigabytes would let a login request exhaust the pod.
func parseHash(encoded string) (params, error) {
	var p params
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=…,t=…,p=…", salt, key
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return p, ErrInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return p, fmt.Errorf("%w: unsupported version %q", ErrInvalidHash, parts[2])
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.time, &p.threads); err != nil {
		return p, fmt.Errorf("%w: parameters %q", ErrInvalidHash, parts[3])
	}
	if p.memory < 8*1024 || p.memory > 256*1024 || p.time < 1 || p.time > 10 || p.threads < 1 {
		return p, fmt.Errorf("%w: parameters out of range %q", ErrInvalidHash, parts[3])
	}
	var err error
	if p.salt, err = b64.DecodeString(parts[4]); err != nil || len(p.salt) < 8 {
		return p, fmt.Errorf("%w: salt", ErrInvalidHash)
	}
	if p.key, err = b64.DecodeString(parts[5]); err != nil || len(p.key) < 16 || len(p.key) > 64 {
		return p, fmt.Errorf("%w: key", ErrInvalidHash)
	}
	return p, nil
}

// ValidateHash reports whether encoded can be used, so a typo in the
// Secret stops the panel at start-up instead of at the first login.
func ValidateHash(encoded string) error {
	_, err := parseHash(encoded)
	return err
}

// verify reports whether password matches the parsed hash. The comparison
// takes the same time for every wrong password (ConstantTimeCompare), so
// timing reveals nothing about how close a guess was.
func verify(p params, password string) bool {
	key := argon2.IDKey([]byte(password), p.salt, p.time, p.memory, p.threads, uint32(len(p.key))) // #nosec G115 -- parseHash caps the key at 64 bytes
	return subtle.ConstantTimeCompare(key, p.key) == 1
}
