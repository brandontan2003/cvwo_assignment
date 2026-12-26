// Package validation holds input rules shared by more than one handler package,
// so auth and users enforce exactly the same limits.
package validation

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	MinUsernameLength    = 1
	MaxUsernameLength    = 30 // characters; users.username VARCHAR(30)
	MaxDisplayNameLength = 50 // users.display_name VARCHAR(50)
	MinPasswordLength    = 15
	MaxPasswordLength    = 64 // characters
	MaxPasswordBytes     = 72 // bcrypt's limit is in bytes
)

// Username expects an already-trimmed value.
func Username(username string) error {
	n := utf8.RuneCountInString(username)
	if n < MinUsernameLength || n > MaxUsernameLength {
		return errors.New("username must be 1-30 characters")
	}
	if !isAllowedName(username) {
		return errors.New("username can't contain emoji or invisible characters")
	}
	return nil
}

// Password is never trimmed: leading or trailing spaces may be intentional.
// It has no character rule, so emoji are allowed.
func Password(password string) error {
	n := utf8.RuneCountInString(password)
	if n < MinPasswordLength || n > MaxPasswordLength {
		return errors.New("password must be 15-64 characters")
	}
	if len(password) > MaxPasswordBytes {
		return errors.New("password must be at most 72 bytes; emoji and non-Latin letters take more than one byte")
	}
	return nil
}

// DisplayName expects the output of NormaliseDisplayName.
func DisplayName(displayName *string) error {
	if displayName == nil {
		return nil
	}
	if utf8.RuneCountInString(*displayName) > MaxDisplayNameLength {
		return errors.New("display name must be at most 50 characters")
	}
	if !isAllowedName(*displayName) {
		return errors.New("display name can't contain emoji or invisible characters")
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
