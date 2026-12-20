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
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}
