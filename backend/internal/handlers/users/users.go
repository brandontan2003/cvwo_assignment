// Package users serves /api/users: reading and editing your own profile.
// Every route here requires login; see routes.go.
package users

import (
	"context"
	"errors"
	"net/http"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/dataaccess"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/google/uuid"
)

// Store is the user data access the handlers need.
type Store interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (models.User, error)
	UpdateDisplayName(ctx context.Context, id uuid.UUID, displayName *string) (models.User, error)
}

type Handler struct {
	Store Store
}

// HandleGetMe: GET /api/users/me. The frontend calls this on page load to
// find out whether the user is still logged in.
//
//	@Summary		Get the logged-in user
//	@Description	Requires login (access_token cookie).
//	@Tags			users
//	@Produce		json
//	@Success		200	{object}	api.SuccessResponse[UserResponse]
//	@Failure		401	{object}	api.ErrorResponse	"Not logged in or session expired"
//	@Failure		500	{object}	api.ErrorResponse
//	@Router			/users/me [get]
func (h *Handler) HandleGetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		api.WriteError(w, http.StatusUnauthorized, api.CodeNotLoggedIn, "not logged in")
		return
	}

	user, err := h.Store.GetUserByID(r.Context(), userID)
	switch {
	case errors.Is(err, dataaccess.ErrNotFound):
		// Valid token, but the account was deleted after it was issued.
		api.WriteError(w, http.StatusUnauthorized, api.CodeAccountNotFound, "account no longer exists")
		return
	case err != nil:
		api.WriteInternalError(w, "get current user", err)
		return
	}
	api.WriteSuccess(w, http.StatusOK, toUserResponse(user))
}

// HandleUpdateMe: PATCH /api/users/me. PATCH, not PUT: PUT means "replace the
// whole resource", under which an omitted field would correctly be cleared.
//
//	@Summary		Update your own profile
//	@Description	Requires login (access_token cookie). Partial update: only fields present in the body change. displayName: omitted leaves it unchanged; null or "" clears it.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			body	body		UpdateMeRequest	true	"New profile"
//	@Success		200		{object}	api.SuccessResponse[UserResponse]
//	@Failure		400		{object}	api.ErrorResponse
//	@Failure		401		{object}	api.ErrorResponse
//	@Failure		500		{object}	api.ErrorResponse
//	@Router			/users/me [patch]
func (h *Handler) HandleUpdateMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		api.WriteError(w, http.StatusUnauthorized, api.CodeNotLoggedIn, "not logged in")
		return
	}

	var req UpdateMeRequest
	if !api.DecodeJSON(w, r, &req) {
		return
	}

	var user models.User
	var err error
	if req.DisplayName.Set {
		req.normalise()
		if err := req.validate(); err != nil {
			api.WriteError(w, http.StatusBadRequest, api.CodeValidationFailed, err.Error())
			return
		}
		user, err = h.Store.UpdateDisplayName(r.Context(), userID, req.DisplayName.Value)
	} else {
		// Nothing to change ({}): still answer with the current profile, so the
		// response is the same shape whatever was sent.
		user, err = h.Store.GetUserByID(r.Context(), userID)
	}
	switch {
	case errors.Is(err, dataaccess.ErrNotFound):
		api.WriteError(w, http.StatusUnauthorized, api.CodeAccountNotFound, "account no longer exists")
		return
	case err != nil:
		api.WriteInternalError(w, "update user", err)
		return
	}
	api.WriteSuccess(w, http.StatusOK, toUserResponse(user))
}
