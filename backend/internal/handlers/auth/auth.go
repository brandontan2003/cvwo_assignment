// Package auth (handlers) serves /api/auth: creating accounts and starting or
// ending a session. It shares the users table through dataaccess but has no
// dependency on the users handlers.
package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	coreauth "github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/dataaccess"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/validation"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const invalidCredentials = "invalid username or password"

// dummyHash is compared against when a username doesn't exist, so a login for
// an unknown user takes as long as one with a wrong password. Without it,
// response timing would reveal which usernames are registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser"), bcrypt.DefaultCost)

// Store is the user data access the handlers need.
type Store interface {
	CreateUser(ctx context.Context, u models.User) (models.User, error)
	GetUserByUsername(ctx context.Context, username string) (models.User, error)
}

type Handler struct {
	Store        Store
	Tokens       *coreauth.TokenService
	CookieSecure bool
}

// HandleRegister: POST /api/auth/register. Creates the account and logs it in.
//
//	@Summary		Create an account and log in
//	@Description	Sets the access_token session cookie.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		RegisterRequest	true	"New account"
//	@Success		201		{object}	api.SuccessResponse[SessionResponse]
//	@Failure		400		{object}	api.ErrorResponse	"Malformed JSON, unknown field, or failed validation"
//	@Failure		409		{object}	api.ErrorResponse	"Username already taken"
//	@Failure		500		{object}	api.ErrorResponse
//	@Router			/auth/register [post]
func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if !api.DecodeJSON(w, r, &req) {
		return
	}
	req.normalise()
	if err := req.validate(); err != nil {
		api.WriteError(w, http.StatusBadRequest, api.CodeValidationFailed, err.Error())
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		api.WriteInternalError(w, "hash password", err)
		return
	}
	hashStr := string(hash)
	id, err := uuid.NewRandom() // v4: fully random, so IDs reveal neither order nor creation time
	if err != nil {
		api.WriteInternalError(w, "generate user id", err)
		return
	}

	user, err := h.Store.CreateUser(r.Context(), models.User{
		UserID:       id,
		Username:     req.Username,
		DisplayName:  req.DisplayName,
		PasswordHash: &hashStr,
	})
	switch {
	case errors.Is(err, dataaccess.ErrUsernameTaken):
		api.WriteError(w, http.StatusConflict, api.CodeUsernameTaken, "username already taken")
		return
	case err != nil:
		api.WriteInternalError(w, "create user", err)
		return
	}

	if !h.startSession(w, user.UserID) {
		return
	}
	api.WriteSuccess(w, http.StatusCreated, toSessionResponse(user))
}

// HandleLogin: POST /api/auth/login
//
//	@Summary		Log in
//	@Description	Sets the access_token session cookie. Unknown username and wrong password return the same 401.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		LoginRequest	true	"Credentials"
//	@Success		200		{object}	api.SuccessResponse[SessionResponse]
//	@Failure		400		{object}	api.ErrorResponse
//	@Failure		401		{object}	api.ErrorResponse	"Invalid username or password"
//	@Failure		500		{object}	api.ErrorResponse
//	@Router			/auth/login [post]
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !api.DecodeJSON(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		api.WriteError(w, http.StatusBadRequest, api.CodeValidationFailed, "username and password are required")
		return
	}
	if validation.HasNullByte(req.Username) {
		api.WriteError(w, http.StatusBadRequest, api.CodeValidationFailed, "username can't contain null characters")
		return
	}

	user, err := h.Store.GetUserByUsername(r.Context(), req.Username)
	switch {
	case errors.Is(err, dataaccess.ErrNotFound):
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		api.WriteError(w, http.StatusUnauthorized, api.CodeInvalidCredentials, invalidCredentials)
		return
	case err != nil:
		api.WriteInternalError(w, "find user", err)
		return
	}

	// Google-only accounts have no password: treat like a wrong password,
	// still running bcrypt so the response time doesn't reveal the difference.
	if user.PasswordHash == nil {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		api.WriteError(w, http.StatusUnauthorized, api.CodeInvalidCredentials, invalidCredentials)
		return
	}

	// Same message for "no such user" and "wrong password": don't reveal which.
	if bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)) != nil {
		api.WriteError(w, http.StatusUnauthorized, api.CodeInvalidCredentials, invalidCredentials)
		return
	}

	if !h.startSession(w, user.UserID) {
		return
	}
	api.WriteSuccess(w, http.StatusOK, toSessionResponse(user))
}

// HandleLogout: POST /api/auth/logout. JWTs are stateless, so logging out means
// deleting the cookie; a copy of the token stays valid until it expires, and can be
// renewed for up to 7 days after login.
//
//	@Summary		Log out
//	@Description	Clears the session cookie. A copy of the token stays valid until it expires, and can be renewed for up to 7 days after login.
//	@Tags			auth
//	@Success		204	"Logged out; cookie cleared"
//	@Router			/auth/logout [post]
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	coreauth.ClearTokenCookie(w, h.CookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

// startSession issues a token and sets the cookie. It writes the error response
// itself and returns false if anything fails.
func (h *Handler) startSession(w http.ResponseWriter, userID uuid.UUID) bool {
	token, err := h.Tokens.Issue(userID)
	if err != nil {
		api.WriteInternalError(w, "issue token", err)
		return false
	}
	coreauth.SetTokenCookie(w, token, h.Tokens.TTL(), h.CookieSecure)
	return true
}
