package users

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/dataaccess"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/google/uuid"
)

// fakeStore is a hand-written Store that records what the handler asked for.
type fakeStore struct {
	user      models.User
	getErr    error
	updateErr error

	getIDs      []uuid.UUID
	updateIDs   []uuid.UUID
	updateNames []*string
	updateCalls int
	getCalls    int
}

func (f *fakeStore) GetUserByID(_ context.Context, id uuid.UUID) (models.User, error) {
	f.getCalls++
	f.getIDs = append(f.getIDs, id)
	if f.getErr != nil {
		return models.User{}, f.getErr
	}
	return f.user, nil
}

func (f *fakeStore) UpdateDisplayName(_ context.Context, id uuid.UUID, displayName *string) (models.User, error) {
	f.updateCalls++
	f.updateIDs = append(f.updateIDs, id)
	f.updateNames = append(f.updateNames, displayName)
	if f.updateErr != nil {
		return models.User{}, f.updateErr
	}
	u := f.user
	u.DisplayName = displayName
	return u, nil
}

// serve sends a request through the real RequireAuth and the handler. If
// loggedInAs is the zero UUID, no cookie is sent.
func serve(t *testing.T, store Store, loggedInAs uuid.UUID, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	tokens := auth.NewTokenService([]byte("test-secret-test-secret-test-secret"), time.Hour)
	h := &Handler{Store: store}

	var handler http.HandlerFunc = h.HandleGetMe
	if method == http.MethodPatch {
		handler = h.HandleUpdateMe
	}
	req := httptest.NewRequest(method, "/api/users/me", strings.NewReader(body))
	if loggedInAs != uuid.Nil {
		token, err := tokens.Issue(loggedInAs)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	}
	rec := httptest.NewRecorder()
	auth.RequireAuth(tokens)(handler).ServeHTTP(rec, req)
	return rec
}

func errorOf(t *testing.T, rec *httptest.ResponseRecorder) api.ErrorResponse {
	t.Helper()
	var e api.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body is not an error envelope: %v: %s", err, rec.Body.String())
	}
	return e
}

func userOf(t *testing.T, rec *httptest.ResponseRecorder) UserResponse {
	t.Helper()
	var s api.SuccessResponse[UserResponse]
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("body is not a user envelope: %v: %s", err, rec.Body.String())
	}
	return s.Result
}

func TestHandleGetMe(t *testing.T) {
	me := uuid.New()
	current := models.User{UserID: me, Username: "alice", DisplayName: strPtr("Alice")}

	t.Run("returns the logged-in user's profile", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, me, http.MethodGet, "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if got := userOf(t, rec); got.UserID != me || got.Username != "alice" || show(got.DisplayName) != `"Alice"` {
			t.Errorf("body = %+v, want alice / Alice / %s", got, me)
		}
		if len(store.getIDs) != 1 || store.getIDs[0] != me {
			t.Errorf("GetUserByID asked for %v, want [%s]", store.getIDs, me)
		}
	})

	t.Run("no cookie returns 401 NOT_LOGGED_IN and the store is never called", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, uuid.Nil, http.MethodGet, "")

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if e := errorOf(t, rec); e.ErrorCode != api.CodeNotLoggedIn {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeNotLoggedIn)
		}
		if store.getCalls != 0 || store.updateCalls != 0 {
			t.Errorf("store called (get=%d, update=%d), want no calls", store.getCalls, store.updateCalls)
		}
	})

	t.Run("ErrNotFound returns 401 ACCOUNT_NOT_FOUND", func(t *testing.T) {
		store := &fakeStore{getErr: dataaccess.ErrNotFound}

		rec := serve(t, store, me, http.MethodGet, "")

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401: %s", rec.Code, rec.Body.String())
		}
		if e := errorOf(t, rec); e.ErrorCode != api.CodeAccountNotFound {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeAccountNotFound)
		}
	})

	t.Run("unexpected store error returns 500 INTERNAL_ERROR with a generic message", func(t *testing.T) {
		store := &fakeStore{getErr: context.DeadlineExceeded}

		rec := serve(t, store, me, http.MethodGet, "")

		assertInternalError(t, rec)
	})
}

func assertInternalError(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	e := errorOf(t, rec)
	if e.ErrorCode != api.CodeInternalError {
		t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeInternalError)
	}
	if e.ErrorMessage != "internal server error" {
		t.Errorf("errorMessage = %q, want the generic %q", e.ErrorMessage, "internal server error")
	}
	if strings.Contains(rec.Body.String(), context.DeadlineExceeded.Error()) {
		t.Errorf("body leaks the store error: %s", rec.Body.String())
	}
}

func TestHandleUpdateMe(t *testing.T) {
	me := uuid.New()
	current := models.User{UserID: me, Username: "alice", DisplayName: strPtr("Alice")}

	t.Run("sets a trimmed display name for the logged-in user", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, me, http.MethodPatch, `{"displayName":"  Bob  "}`)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if store.updateCalls != 1 || store.updateIDs[0] != me || show(store.updateNames[0]) != `"Bob"` {
			t.Errorf("UpdateDisplayName calls = %d ids = %v names = %v, want one call for %s with \"Bob\"",
				store.updateCalls, store.updateIDs, store.updateNames, me)
		}
		if got := userOf(t, rec); show(got.DisplayName) != `"Bob"` {
			t.Errorf("response displayName = %s, want \"Bob\"", show(got.DisplayName))
		}
	})

	t.Run("null clears the display name", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, me, http.MethodPatch, `{"displayName":null}`)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if store.updateCalls != 1 || store.updateNames[0] != nil {
			t.Errorf("UpdateDisplayName calls = %d names = %v, want one call with nil", store.updateCalls, store.updateNames)
		}
	})

	t.Run("no cookie returns 401 NOT_LOGGED_IN and nothing is saved", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, uuid.Nil, http.MethodPatch, `{"displayName":"Bob"}`)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if e := errorOf(t, rec); e.ErrorCode != api.CodeNotLoggedIn {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeNotLoggedIn)
		}
		if store.getCalls != 0 || store.updateCalls != 0 {
			t.Errorf("store called (get=%d, update=%d), want no calls", store.getCalls, store.updateCalls)
		}
	})

	t.Run("ErrNotFound on update returns 401 ACCOUNT_NOT_FOUND", func(t *testing.T) {
		store := &fakeStore{updateErr: dataaccess.ErrNotFound}

		rec := serve(t, store, me, http.MethodPatch, `{"displayName":"Bob"}`)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401: %s", rec.Code, rec.Body.String())
		}
		if e := errorOf(t, rec); e.ErrorCode != api.CodeAccountNotFound {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeAccountNotFound)
		}
	})

	t.Run("ErrNotFound on an empty-body patch returns 401 ACCOUNT_NOT_FOUND", func(t *testing.T) {
		store := &fakeStore{getErr: dataaccess.ErrNotFound}

		rec := serve(t, store, me, http.MethodPatch, `{}`)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401: %s", rec.Code, rec.Body.String())
		}
		if e := errorOf(t, rec); e.ErrorCode != api.CodeAccountNotFound {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeAccountNotFound)
		}
	})

	t.Run("empty body never calls UpdateDisplayName and returns the current profile", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, me, http.MethodPatch, `{}`)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if store.updateCalls != 0 {
			t.Errorf("UpdateDisplayName calls = %d, want 0", store.updateCalls)
		}
		if got := userOf(t, rec); got.UserID != me || show(got.DisplayName) != `"Alice"` {
			t.Errorf("body = %+v, want the current profile", got)
		}
	})

	t.Run("51-character display name returns 400 and nothing is saved", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, me, http.MethodPatch, `{"displayName":"`+strings.Repeat("a", 51)+`"}`)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
		if e := errorOf(t, rec); e.ErrorCode != api.CodeValidationFailed {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeValidationFailed)
		}
		if store.updateCalls != 0 {
			t.Errorf("UpdateDisplayName calls = %d, want 0", store.updateCalls)
		}
	})

	t.Run("50-character display name is accepted", func(t *testing.T) {
		store := &fakeStore{user: current}

		rec := serve(t, store, me, http.MethodPatch, `{"displayName":"`+strings.Repeat("a", 50)+`"}`)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if store.updateCalls != 1 {
			t.Errorf("UpdateDisplayName calls = %d, want 1", store.updateCalls)
		}
	})
}
