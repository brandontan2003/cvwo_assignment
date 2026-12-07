package models

import (
	"time"

	"github.com/google/uuid"
)

type Post struct {
	PostID    uuid.UUID `db:"post_id"`
	TopicID   uuid.UUID `db:"topic_id"`
	Title     string    `db:"title"`
	Content   string    `db:"content"`
	IsDeleted bool      `db:"is_deleted"`
	CreatedBy uuid.UUID `db:"created_by"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
