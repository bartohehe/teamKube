package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/bartohehe/teamkube/internal/auth"
)

// minPasswordLen is the shortest password hash-password accepts. With the
// login limit (5 tries per 15 minutes) online guessing is slow anyway, but a
// leaked hash can be attacked offline, where only length helps.
const minPasswordLen = 12

// hashPassword implements `teamkube hash-password`: it reads a password and
// prints its argon2id hash for TEAMKUBE_PASSWORD_HASH.
//
// On a terminal the password is read twice without echo. Otherwise (a pipe,
// e.g. in a script) it reads one line from stdin.
func hashPassword() error {
	fd := int(os.Stdin.Fd()) // #nosec G115 -- a file descriptor fits in an int
	var password string
	if term.IsTerminal(fd) {
		first, err := prompt(fd, "Hasło do panelu: ")
		if err != nil {
			return err
		}
		second, err := prompt(fd, "Powtórz hasło: ")
		if err != nil {
			return err
		}
		if first != second {
			return errors.New("passwords differ")
		}
		password = first
	} else {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return fmt.Errorf("read password from stdin: %w", err)
		}
		password = strings.TrimRight(line, "\r\n")
	}

	if utf8.RuneCountInString(password) < minPasswordLen {
		return fmt.Errorf("password too short: use at least %d characters", minPasswordLen)
	}

	hash, err := auth.Hash(password)
	if err != nil {
		return err
	}
	fmt.Println(hash)
	fmt.Fprintln(os.Stderr, "\nUse it in single quotes, so the shell keeps the $ signs, e.g. in .env:")
	fmt.Fprintf(os.Stderr, "TEAMKUBE_PASSWORD_HASH='%s'\n", hash)
	return nil
}

// prompt reads a line from the terminal without echoing it.
func prompt(fd int, label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return string(b), nil
}
