// Package validation holds input rules shared by more than one handler package,
// so auth and users enforce exactly the same limits.
package validation

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MinUsernameLength    = 3
	MaxUsernameLength    = 30 // users.username VARCHAR(30)
	MaxDisplayNameLength = 50 // users.display_name VARCHAR(50)
	MinPasswordLength    = 8
	MaxPasswordBytes     = 72 // bcrypt ignores everything after 72 bytes
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// Username expects an already-trimmed value.
func Username(username string) error {
	n := utf8.RuneCountInString(username)
	if n < MinUsernameLength || n > MaxUsernameLength {
		return errors.New("username must be 3-30 characters")
	}
	if !usernamePattern.MatchString(username) {
		return errors.New("username may only contain letters, digits and underscores")
	}
	return nil
}

// Password is never trimmed: leading or trailing spaces may be intentional.
func Password(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return errors.New("password must be at least 8 characters")
	}
	if len(password) > MaxPasswordBytes { // bytes, because bcrypt's limit is in bytes
		return errors.New("password is too long")
	}
	return nil
}

// DisplayName expects the output of NormaliseDisplayName.
func DisplayName(displayName *string) error {
	if displayName != nil && utf8.RuneCountInString(*displayName) > MaxDisplayNameLength {
		return errors.New("display name must be at most 50 characters")
	}
	return nil
}

// NormaliseDisplayName trims the value and turns blank into nil, so an empty
// display name is stored as NULL rather than "".
func NormaliseDisplayName(displayName *string) *string {
	if displayName == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*displayName)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
