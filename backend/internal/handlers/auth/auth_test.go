package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	coreauth "github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/dataaccess"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// fakeStore is a hand-written Store. It records every call so tests can assert
// what the handler asked the database to do.
type fakeStore struct {
	createErr error
	getUser   models.User
	getErr    error

	createCalls  int
	lookupCalls  int
	lookupNames  []string
	lastCreateIn models.User
}

func (f *fakeStore) CreateUser(_ context.Context, u models.User) (models.User, error) {
	f.createCalls++
	f.lastCreateIn = u
	if f.createErr != nil {
		return models.User{}, f.createErr
	}
	return u, nil
}

func (f *fakeStore) GetUserByUsername(_ context.Context, username string) (models.User, error) {
	f.lookupCalls++
	f.lookupNames = append(f.lookupNames, username)
	if f.getErr != nil {
		return models.User{}, f.getErr
	}
	return f.getUser, nil
}

func newHandler(store Store) *Handler {
	return &Handler{
		Store:  store,
		Tokens: coreauth.NewTokenService([]byte("test-secret-test-secret-test-secret"), time.Hour),
	}
}

func post(t *testing.T, fn http.HandlerFunc, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	fn(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == coreauth.CookieName {
			return c
		}
	}
	return nil
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) api.ErrorResponse {
	t.Helper()
	var e api.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body is not an error envelope: %v: %s", err, rec.Body.String())
	}
	return e
}

func decodeSession(t *testing.T, rec *httptest.ResponseRecorder) SessionResponse {
	t.Helper()
	var s api.SuccessResponse[SessionResponse]
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("body is not a session envelope: %v: %s", err, rec.Body.String())
	}
	return s.Result
}

func hashOf(t *testing.T, password string) *string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	s := string(h)
	return &s
}

const validPassword = "correct horse battery" // 21 characters

func TestHandleRegister(t *testing.T) {
	t.Run("valid input returns 201, session body, cookie and a bcrypt hash of the password", func(t *testing.T) {
		store := &fakeStore{}
		h := newHandler(store)

		rec := post(t, h.HandleRegister, "/api/auth/register",
			`{"username":"  alice  ","displayName":"Alice","password":"`+validPassword+`"}`)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
		}
		if store.createCalls != 1 {
			t.Fatalf("CreateUser calls = %d, want 1", store.createCalls)
		}
		got := store.lastCreateIn
		if got.Username != "alice" {
			t.Errorf("stored username = %q, want %q (trimmed)", got.Username, "alice")
		}
		if got.UserID == uuid.Nil {
			t.Error("stored user has no ID")
		}
		if got.PasswordHash == nil {
			t.Fatal("stored user has no password hash")
		}
		if *got.PasswordHash == validPassword {
			t.Error("password stored in plain text")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*got.PasswordHash), []byte(validPassword)); err != nil {
			t.Errorf("stored hash does not match the password: %v", err)
		}

		body := decodeSession(t, rec)
		if body.UserID != got.UserID || body.Username != "alice" {
			t.Errorf("body = %+v, want userId %s and username alice", body, got.UserID)
		}
		if body.DisplayName == nil || *body.DisplayName != "Alice" {
			t.Errorf("displayName = %v, want Alice", body.DisplayName)
		}
		if strings.Contains(rec.Body.String(), "passwordHash") || strings.Contains(rec.Body.String(), *got.PasswordHash) {
			t.Errorf("body leaks the hash: %s", rec.Body.String())
		}

		c := sessionCookie(rec)
		if c == nil || c.Value == "" {
			t.Fatal("no session cookie set")
		}
		if !c.HttpOnly {
			t.Error("session cookie is not HttpOnly")
		}
		sess, err := h.Tokens.Parse(c.Value)
		if err != nil || sess.UserID != got.UserID {
			t.Errorf("cookie token = (%v, %v), want a token for user %s", sess.UserID, err, got.UserID)
		}
	})

	t.Run("taken username returns 409 USERNAME_TAKEN and no cookie", func(t *testing.T) {
		store := &fakeStore{createErr: dataaccess.ErrUsernameTaken}
		h := newHandler(store)

		rec := post(t, h.HandleRegister, "/api/auth/register",
			`{"username":"alice","password":"`+validPassword+`"}`)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
		}
		if e := decodeError(t, rec); e.ErrorCode != api.CodeUsernameTaken {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeUsernameTaken)
		}
		if c := sessionCookie(rec); c != nil {
			t.Errorf("cookie set on a failed register: %+v", c)
		}
	})

	t.Run("14-character password returns 400 and the store is never called", func(t *testing.T) {
		store := &fakeStore{}
		h := newHandler(store)

		rec := post(t, h.HandleRegister, "/api/auth/register",
			`{"username":"alice","password":"`+strings.Repeat("a", 14)+`"}`)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
		if e := decodeError(t, rec); e.ErrorCode != api.CodeValidationFailed {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeValidationFailed)
		}
		if store.createCalls != 0 || store.lookupCalls != 0 {
			t.Errorf("store called (create=%d, lookup=%d), want no calls", store.createCalls, store.lookupCalls)
		}
		if c := sessionCookie(rec); c != nil {
			t.Errorf("cookie set on a rejected register: %+v", c)
		}
	})

	t.Run("null byte in the username returns 400 with the username message and the store is never called", func(t *testing.T) {
		store := &fakeStore{}
		h := newHandler(store)

		rec := post(t, h.HandleRegister, "/api/auth/register",
			`{"username":"ali\u0000ce","password":"`+validPassword+`"}`)

		assertRegisterRejected(t, rec, store, "username can't contain emoji or invisible characters")
	})

	t.Run("null byte in the display name returns 400 with the display name message and the store is never called", func(t *testing.T) {
		store := &fakeStore{}
		h := newHandler(store)

		rec := post(t, h.HandleRegister, "/api/auth/register",
			`{"username":"alice","displayName":"Al\u0000ice","password":"`+validPassword+`"}`)

		assertRegisterRejected(t, rec, store, "display name can't contain emoji or invisible characters")
	})

	t.Run("unexpected store error returns 500 INTERNAL_ERROR with a generic message", func(t *testing.T) {
		store := &fakeStore{createErr: context.DeadlineExceeded}
		h := newHandler(store)

		rec := post(t, h.HandleRegister, "/api/auth/register",
			`{"username":"alice","password":"`+validPassword+`"}`)

		assertInternalError(t, rec)
	})
}

// assertRegisterRejected checks a 400 VALIDATION_FAILED with the given message,
// no store call and no cookie.
func assertRegisterRejected(t *testing.T, rec *httptest.ResponseRecorder, store *fakeStore, wantMessage string) {
	t.Helper()
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	e := decodeError(t, rec)
	if e.ErrorCode != api.CodeValidationFailed {
		t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeValidationFailed)
	}
	if e.ErrorMessage != wantMessage {
		t.Errorf("errorMessage = %q, want %q", e.ErrorMessage, wantMessage)
	}
	if store.createCalls != 0 || store.lookupCalls != 0 {
		t.Errorf("store called (create=%d, lookup=%d), want no calls", store.createCalls, store.lookupCalls)
	}
	if c := sessionCookie(rec); c != nil {
		t.Errorf("cookie set on a rejected register: %+v", c)
	}
}

func assertInternalError(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	e := decodeError(t, rec)
	if e.ErrorCode != api.CodeInternalError {
		t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeInternalError)
	}
	if e.ErrorMessage != "internal server error" {
		t.Errorf("errorMessage = %q, want the generic %q", e.ErrorMessage, "internal server error")
	}
	if strings.Contains(rec.Body.String(), context.DeadlineExceeded.Error()) {
		t.Errorf("body leaks the store error: %s", rec.Body.String())
	}
	if c := sessionCookie(rec); c != nil {
		t.Errorf("cookie set on a 500: %+v", c)
	}
}

func TestHandleLogin(t *testing.T) {
	userID := uuid.New()
	alice := models.User{UserID: userID, Username: "alice", PasswordHash: hashOf(t, validPassword)}

	t.Run("right password returns 200, session body and a cookie", func(t *testing.T) {
		store := &fakeStore{getUser: alice}
		h := newHandler(store)

		rec := post(t, h.HandleLogin, "/api/auth/login",
			`{"username":"  alice ","password":"`+validPassword+`"}`)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if len(store.lookupNames) != 1 || store.lookupNames[0] != "alice" {
			t.Errorf("looked up %v, want [alice] (trimmed)", store.lookupNames)
		}
		if body := decodeSession(t, rec); body.UserID != userID || body.Username != "alice" {
			t.Errorf("body = %+v, want user %s / alice", body, userID)
		}
		c := sessionCookie(rec)
		if c == nil || c.Value == "" {
			t.Fatal("no session cookie set")
		}
		if sess, err := h.Tokens.Parse(c.Value); err != nil || sess.UserID != userID {
			t.Errorf("cookie token = (%v, %v), want a token for user %s", sess.UserID, err, userID)
		}
	})

	t.Run("wrong password, unknown username and Google-only account give the same 401 and no cookie", func(t *testing.T) {
		googleSub := "google-123"
		cases := []struct {
			name  string
			store *fakeStore
		}{
			{"wrong password", &fakeStore{getUser: alice}},
			{"unknown username", &fakeStore{getErr: dataaccess.ErrNotFound}},
			{"google-only account", &fakeStore{getUser: models.User{UserID: uuid.New(), Username: "alice", GoogleSub: &googleSub}}},
		}
		bodies := make([]string, len(cases))
		for i, tc := range cases {
			h := newHandler(tc.store)
			rec := post(t, h.HandleLogin, "/api/auth/login", `{"username":"alice","password":"not the password"}`)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s: status = %d, want 401: %s", tc.name, rec.Code, rec.Body.String())
			}
			if e := decodeError(t, rec); e.ErrorCode != api.CodeInvalidCredentials {
				t.Errorf("%s: errorCode = %q, want %q", tc.name, e.ErrorCode, api.CodeInvalidCredentials)
			}
			if c := sessionCookie(rec); c != nil {
				t.Errorf("%s: cookie set on a failed login: %+v", tc.name, c)
			}
			if tc.store.lookupCalls != 1 {
				t.Errorf("%s: lookup calls = %d, want 1", tc.name, tc.store.lookupCalls)
			}
			bodies[i] = rec.Body.String()
		}
		for i := 1; i < len(bodies); i++ {
			if bodies[i] != bodies[0] {
				t.Errorf("%s body differs from %s body:\n%q\n%q", cases[i].name, cases[0].name, bodies[i], bodies[0])
			}
		}
	})

	t.Run("null byte in the username returns 400 and the store is never called", func(t *testing.T) {
		store := &fakeStore{getUser: alice}
		h := newHandler(store)

		rec := post(t, h.HandleLogin, "/api/auth/login", `{"username":"ali\u0000ce","password":"`+validPassword+`"}`)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
		e := decodeError(t, rec)
		if e.ErrorCode != api.CodeValidationFailed {
			t.Errorf("errorCode = %q, want %q", e.ErrorCode, api.CodeValidationFailed)
		}
		if want := "username can't contain null characters"; e.ErrorMessage != want {
			t.Errorf("errorMessage = %q, want %q", e.ErrorMessage, want)
		}
		if store.lookupCalls != 0 {
			t.Errorf("GetUserByUsername calls = %d, want 0", store.lookupCalls)
		}
		if c := sessionCookie(rec); c != nil {
			t.Errorf("cookie set on a rejected login: %+v", c)
		}
	})

	t.Run("unexpected store error returns 500 INTERNAL_ERROR with a generic message", func(t *testing.T) {
		store := &fakeStore{getErr: context.DeadlineExceeded}
		h := newHandler(store)

		rec := post(t, h.HandleLogin, "/api/auth/login", `{"username":"alice","password":"`+validPassword+`"}`)

		assertInternalError(t, rec)
	})
}

func TestHandleLogout(t *testing.T) {
	t.Run("returns 204 and a cleared cookie", func(t *testing.T) {
		h := newHandler(&fakeStore{})

		rec := post(t, h.HandleLogout, "/api/auth/logout", "")

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
		c := sessionCookie(rec)
		if c == nil {
			t.Fatal("no Set-Cookie for the session cookie")
		}
		if c.Value != "" || c.MaxAge >= 0 {
			t.Errorf("cookie = (value %q, MaxAge %d), want empty value and negative MaxAge", c.Value, c.MaxAge)
		}
	})
}

func TestSessionCookieSecureFlag(t *testing.T) {
	alice := models.User{UserID: uuid.New(), Username: "alice", PasswordHash: hashOf(t, validPassword)}
	loginBody := `{"username":"alice","password":"` + validPassword + `"}`

	for _, secure := range []bool{true, false} {
		name := "CookieSecure false leaves Secure unset"
		if secure {
			name = "CookieSecure true sets Secure"
		}
		t.Run("login: "+name, func(t *testing.T) {
			h := newHandler(&fakeStore{getUser: alice})
			h.CookieSecure = secure

			rec := post(t, h.HandleLogin, "/api/auth/login", loginBody)

			c := sessionCookie(rec)
			if rec.Code != http.StatusOK || c == nil {
				t.Fatalf("status = %d, cookie = %v, want 200 and a cookie", rec.Code, c)
			}
			if c.Secure != secure {
				t.Errorf("cookie Secure = %v, want %v", c.Secure, secure)
			}
		})
		t.Run("logout: "+name, func(t *testing.T) {
			h := newHandler(&fakeStore{})
			h.CookieSecure = secure

			rec := post(t, h.HandleLogout, "/api/auth/logout", "")

			c := sessionCookie(rec)
			if c == nil {
				t.Fatal("no Set-Cookie for the session cookie")
			}
			if c.Secure != secure {
				t.Errorf("cookie Secure = %v, want %v", c.Secure, secure)
			}
		})
	}
}
