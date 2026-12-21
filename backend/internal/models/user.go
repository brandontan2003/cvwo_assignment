package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserID       uuid.UUID `db:"user_id"`
	DisplayName  *string   `db:"display_name"`
	Username     string    `db:"username"`
	IsDeleted    bool      `db:"is_deleted"`
	PasswordHash *string   `db:"password_hash"` // nil for Google-only accounts
	GoogleSub    *string   `db:"google_sub"`    // Google's stable account ID; nil for password-only accounts
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}
