package models

import (
	"time"

	"github.com/google/uuid"
)

type Topic struct {
	TopicID     uuid.UUID `db:"topic_id"`
	Title       string    `db:"title"`
	Description *string   `db:"description"`
	CreatedBy   uuid.UUID `db:"created_by"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
