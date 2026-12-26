package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	authhandlers "github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/users"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/routes"
	"github.com/google/uuid"
)

// fakeAuthStore and fakeUsersStore are hand-written Stores that count calls,
// so a test can show that an unknown route never reached a handler.
type fakeAuthStore struct{ calls int }

func (f *fakeAuthStore) CreateUser(context.Context, models.User) (models.User, error) {
	f.calls++
	return models.User{}, nil
}

func (f *fakeAuthStore) GetUserByUsername(context.Context, string) (models.User, error) {
	f.calls++
	return models.User{}, nil
}

type fakeUsersStore struct {
	user  models.User
	calls int
}

func (f *fakeUsersStore) GetUserByID(context.Context, uuid.UUID) (models.User, error) {
	f.calls++
	return f.user, nil
}

func (f *fakeUsersStore) UpdateDisplayName(context.Context, uuid.UUID, *string) (models.User, error) {
	f.calls++
	return f.user, nil
}

type env struct {
	handler    http.Handler
	authStore  *fakeAuthStore
	usersStore *fakeUsersStore
	cookie     *http.Cookie // a valid session
}

func newEnv(t *testing.T) *env {
	t.Helper()
	tokens := auth.NewTokenService([]byte("test-secret-test-secret-test-secret"), time.Hour)
	id := uuid.New()
	token, err := tokens.Issue(id)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	e := &env{
		authStore:  &fakeAuthStore{},
		usersStore: &fakeUsersStore{user: models.User{UserID: id, Username: "alice"}},
		cookie:     &http.Cookie{Name: auth.CookieName, Value: token},
	}
	e.handler = Setup(routes.Handlers{
		Auth:   &authhandlers.Handler{Store: e.authStore, Tokens: tokens},
		Users:  &users.Handler{Store: e.usersStore},
		Tokens: tokens,
	}, false)
	return e
}

func (e *env) do(method, path string, withCookie bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if withCookie {
		req.AddCookie(e.cookie)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

type errorBody struct {
	ErrorCode    string `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

func assertEnvelope(t *testing.T, rec *httptest.ResponseRecorder, status int, code, message string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v (body %q)", err, rec.Body.String())
	}
	if body.ErrorCode != code {
		t.Errorf("errorCode = %q, want %q", body.ErrorCode, code)
	}
	if body.ErrorMessage != message {
		t.Errorf("errorMessage = %q, want %q", body.ErrorMessage, message)
	}
}

// allowedMethods splits the Allow header into a sorted list, so the test does
// not depend on the order of the methods in the header.
func allowedMethods(rec *httptest.ResponseRecorder) []string {
	var out []string
	for _, v := range rec.Header().Values("Allow") {
		for _, m := range strings.Split(v, ",") {
			if m = strings.TrimSpace(m); m != "" {
				out = append(out, m)
			}
		}
	}
	sort.Strings(out)
	return out
}

func assertAllow(t *testing.T, rec *httptest.ResponseRecorder, want ...string) {
	t.Helper()
	sort.Strings(want)
	got := allowedMethods(rec)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Allow = %v (header %q), want %v", got, rec.Header().Values("Allow"), want)
	}
}

func TestUnknownURLReturnsNotFoundEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name, method, path string
	}{
		{"root GET", http.MethodGet, "/nope"},
		{"api GET", http.MethodGet, "/api/nope"},
		{"api POST", http.MethodPost, "/api/nope"},
		{"unknown path inside the auth subrouter", http.MethodGet, "/api/auth/nope"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			rec := e.do(tc.method, tc.path, false)
			assertEnvelope(t, rec, http.StatusNotFound, "NOT_FOUND", "no such endpoint")
			if e.authStore.calls+e.usersStore.calls != 0 {
				t.Errorf("store was called for an unknown URL")
			}
		})
	}
}

func TestUnknownURLInsideLoginProtectedGroup(t *testing.T) {
	t.Run("guest gets 401 because the auth check runs first", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodGet, "/api/users/nope", false)
		assertEnvelope(t, rec, http.StatusUnauthorized, "NOT_LOGGED_IN", "not logged in")
	})
	t.Run("logged-in user gets 404 envelope", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodGet, "/api/users/nope", true)
		assertEnvelope(t, rec, http.StatusNotFound, "NOT_FOUND", "no such endpoint")
	})
}

func TestUserByIDRouteIsGone(t *testing.T) {
	e := newEnv(t)
	id := e.usersStore.user.UserID.String()

	rec := e.do(http.MethodGet, "/api/users/"+id, true)

	assertEnvelope(t, rec, http.StatusNotFound, "NOT_FOUND", "no such endpoint")
	if e.authStore.calls+e.usersStore.calls != 0 {
		t.Errorf("store was called for a removed route")
	}
}

func TestWrongMethodReturnsMethodNotAllowedEnvelope(t *testing.T) {
	t.Run("login accepts only POST", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodGet, "/api/auth/login", false)
		assertEnvelope(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		assertAllow(t, rec, http.MethodPost)
		if e.authStore.calls != 0 {
			t.Errorf("store was called for a wrong method")
		}
	})
	t.Run("register and logout list POST too", func(t *testing.T) {
		for _, path := range []string{"/api/auth/register", "/api/auth/logout"} {
			e := newEnv(t)
			rec := e.do(http.MethodDelete, path, false)
			assertEnvelope(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			assertAllow(t, rec, http.MethodPost)
		}
	})
	t.Run("users/me lists every method it accepts", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodDelete, "/api/users/me", true)
		assertEnvelope(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		assertAllow(t, rec, http.MethodGet, http.MethodPatch)
		if e.usersStore.calls != 0 {
			t.Errorf("store was called for a wrong method")
		}
	})
	t.Run("users/me for a guest is 401 because the auth check runs first", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodDelete, "/api/users/me", false)
		assertEnvelope(t, rec, http.StatusUnauthorized, "NOT_LOGGED_IN", "not logged in")
	})
}

func TestExistingRoutesStillAnswer(t *testing.T) {
	t.Run("logout is 204", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodPost, "/api/auth/logout", false)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
	})
	t.Run("users/me with a session is 200", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodGet, "/api/users/me", true)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
		}
		if e.usersStore.calls != 1 {
			t.Errorf("store calls = %d, want 1", e.usersStore.calls)
		}
	})
	t.Run("users/me without a session is still 401", func(t *testing.T) {
		e := newEnv(t)
		rec := e.do(http.MethodGet, "/api/users/me", false)
		assertEnvelope(t, rec, http.StatusUnauthorized, "NOT_LOGGED_IN", "not logged in")
	})
}

// send is like do, but lets a test set headers and a JSON body. A request
// from httptest.NewRequest has Host "example.com".
func (e *env) send(method, path, body string, headers map[string]string, withCookie bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if withCookie {
		req.AddCookie(e.cookie)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

const (
	loginBody    = `{"username":"alice","password":"correct horse battery"}`
	registerBody = `{"username":"alice","password":"correct horse battery"}`
	patchBody    = `{"displayName":"Alice"}`
)

type crossCase struct {
	name, path, body string
}

var stateChangingAuthCases = []crossCase{
	{"login", "/api/auth/login", loginBody},
	{"register", "/api/auth/register", registerBody},
	{"logout", "/api/auth/logout", ""},
}

func assertBlocked(t *testing.T, e *env, rec *httptest.ResponseRecorder) {
	t.Helper()
	assertEnvelope(t, rec, http.StatusForbidden, "CROSS_ORIGIN_REQUEST", "cross-origin request blocked")
	if c := rec.Header().Values("Set-Cookie"); len(c) != 0 {
		t.Errorf("Set-Cookie = %v, want none", c)
	}
	if e.authStore.calls+e.usersStore.calls != 0 {
		t.Errorf("store was called for a blocked request")
	}
}

func TestCrossSiteAuthPostsAreBlocked(t *testing.T) {
	for _, tc := range stateChangingAuthCases {
		t.Run(tc.name+" with Sec-Fetch-Site cross-site", func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, tc.path, tc.body, map[string]string{"Sec-Fetch-Site": "cross-site"}, false)
			assertBlocked(t, e, rec)
		})
	}
}

func TestSameSiteAndForeignOriginAuthPostsAreBlocked(t *testing.T) {
	for _, tc := range stateChangingAuthCases {
		t.Run(tc.name+" with Sec-Fetch-Site same-site", func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, tc.path, tc.body, map[string]string{"Sec-Fetch-Site": "same-site"}, false)
			assertBlocked(t, e, rec)
		})
		t.Run(tc.name+" with no Sec-Fetch-Site and a different Origin host", func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, tc.path, tc.body, map[string]string{"Origin": "https://evil.example"}, false)
			assertBlocked(t, e, rec)
		})
		t.Run(tc.name+" with no Sec-Fetch-Site and Origin null", func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, tc.path, tc.body, map[string]string{"Origin": "null"}, false)
			assertBlocked(t, e, rec)
		})
	}
}

func TestCrossSiteProfileUpdateIsBlocked(t *testing.T) {
	e := newEnv(t)
	rec := e.send(http.MethodPatch, "/api/users/me", patchBody, map[string]string{"Sec-Fetch-Site": "cross-site"}, true)
	assertBlocked(t, e, rec)
}

func TestSameOriginAndHeaderlessRequestsStillWork(t *testing.T) {
	variants := []struct {
		name    string
		headers map[string]string
	}{
		{"Sec-Fetch-Site same-origin", map[string]string{"Sec-Fetch-Site": "same-origin"}},
		{"matching Origin and Host", map[string]string{"Origin": "http://example.com"}},
		{"neither header", nil},
	}
	for _, v := range variants {
		t.Run("login with "+v.name, func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, "/api/auth/login", loginBody, v.headers, false)
			if rec.Code == http.StatusForbidden {
				t.Fatalf("status = 403, want the request to reach the handler (body %q)", rec.Body.String())
			}
			if e.authStore.calls == 0 {
				t.Errorf("store was not called, want the request to reach the handler")
			}
		})
		t.Run("register with "+v.name, func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, "/api/auth/register", registerBody, v.headers, false)
			if rec.Code != http.StatusCreated {
				t.Fatalf("status = %d, want 201 (body %q)", rec.Code, rec.Body.String())
			}
			if e.authStore.calls != 1 {
				t.Errorf("store calls = %d, want 1", e.authStore.calls)
			}
		})
		t.Run("logout with "+v.name, func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPost, "/api/auth/logout", "", v.headers, false)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", rec.Code)
			}
		})
		t.Run("profile update with "+v.name, func(t *testing.T) {
			e := newEnv(t)
			rec := e.send(http.MethodPatch, "/api/users/me", patchBody, v.headers, true)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
			}
			if e.usersStore.calls == 0 {
				t.Errorf("store was not called, want the update to go through")
			}
		})
	}
}

func TestCrossSiteReadIsNotBlocked(t *testing.T) {
	e := newEnv(t)
	rec := e.send(http.MethodGet, "/api/users/me", "", map[string]string{"Sec-Fetch-Site": "cross-site"}, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if e.usersStore.calls != 1 {
		t.Errorf("store calls = %d, want 1", e.usersStore.calls)
	}
}
