package users

import (
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/validation"
	"github.com/google/uuid"
)

// UserResponse is the public view of a user: no password hash, no is_deleted.
type UserResponse struct {
	UserID      uuid.UUID `json:"userId"`
	Username    string    `json:"username"`
	DisplayName *string   `json:"displayName"`
	CreatedAt   time.Time `json:"createdAt"`
}

func toUserResponse(u models.User) UserResponse {
	return UserResponse{
		UserID:      u.UserID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		CreatedAt:   u.CreatedAt,
	}
}

// UpdateMeRequest is a partial update of the caller's own profile: only the
// fields present in the body change. For displayName:
//
//	omitted        left unchanged
//	null or ""     cleared (blank is stored as NULL, the same as at register)
//	"text"         set
//
// Usernames are permanent, so there is no username field.
type UpdateMeRequest struct {
	DisplayName api.Optional[string] `json:"displayName" swaggertype:"string" extensions:"x-nullable"`
}

func (r *UpdateMeRequest) normalise() {
	r.DisplayName.Value = validation.NormaliseDisplayName(r.DisplayName.Value)
}

func (r UpdateMeRequest) validate() error {
	return validation.DisplayName(r.DisplayName.Value)
}
