package auth

import (
	"strings"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/validation"
	"github.com/google/uuid"
)

type RegisterRequest struct {
	Username    string  `json:"username"`
	DisplayName *string `json:"displayName"`
	Password    string  `json:"password"`
}

func (r *RegisterRequest) normalise() {
	r.Username = strings.TrimSpace(r.Username)
	r.DisplayName = validation.NormaliseDisplayName(r.DisplayName)
}

func (r RegisterRequest) validate() error {
	if err := validation.Username(r.Username); err != nil {
		return err
	}
	if err := validation.DisplayName(r.DisplayName); err != nil {
		return err
	}
	return validation.Password(r.Password)
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// SessionResponse describes who is logged in. The token itself is never in the
// body: it travels only in the httpOnly cookie.
type SessionResponse struct {
	UserID      uuid.UUID `json:"userId"`
	Username    string    `json:"username"`
	DisplayName *string   `json:"displayName"`
}

func toSessionResponse(u models.User) SessionResponse {
	return SessionResponse{
		UserID:      u.UserID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
	}
}
