package models

import (
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	CommentID uuid.UUID `db:"comment_id"`
	PostID    uuid.UUID `db:"post_id"`
	Content   string    `db:"content"`
	IsDeleted bool      `db:"is_deleted"`
	CreatedBy uuid.UUID `db:"created_by"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
