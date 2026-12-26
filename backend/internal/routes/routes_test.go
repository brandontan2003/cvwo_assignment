package routes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	authhandlers "github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/users"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/routes"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var secret = []byte("test-secret-test-secret-test-secret")

type fakeAuthStore struct{}

func (fakeAuthStore) CreateUser(context.Context, models.User) (models.User, error) {
	return models.User{}, nil
}

func (fakeAuthStore) GetUserByUsername(context.Context, string) (models.User, error) {
	return models.User{}, nil
}

type fakeUsersStore struct{ user models.User }

func (f fakeUsersStore) GetUserByID(context.Context, uuid.UUID) (models.User, error) {
	return f.user, nil
}

func (f fakeUsersStore) UpdateDisplayName(context.Context, uuid.UUID, *string) (models.User, error) {
	return f.user, nil
}

// serve builds the real routes with fake stores and sends one request that
// carries a session token issued with the given lifetime.
func serve(t *testing.T, method, path string, tokenLife time.Duration, secure bool) (*httptest.ResponseRecorder, *auth.TokenService) {
	t.Helper()
	tokens := auth.NewTokenService(secret, time.Hour)
	id := uuid.New()
	// A second service with the same secret and a shorter lifetime makes a
	// token that has only tokenLife left.
	token, err := auth.NewTokenService(secret, tokenLife).Issue(id)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	r := chi.NewRouter()
	r.Group(routes.GetRoutes(routes.Handlers{
		Auth:   &authhandlers.Handler{Store: fakeAuthStore{}, Tokens: tokens, CookieSecure: secure},
		Users:  &users.Handler{Store: fakeUsersStore{user: models.User{UserID: id, Username: "alice"}}},
		Tokens: tokens,
	}))

	req := httptest.NewRequest(method, path, nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec, tokens
}

func sessionCookies(rec *httptest.ResponseRecorder) []*http.Cookie {
	var out []*http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName {
			out = append(out, c)
		}
	}
	return out
}

func TestSessionRenewedWhenLittleTimeLeft(t *testing.T) {
	for _, secure := range []bool{false, true} {
		name := "insecure cookie"
		if secure {
			name = "secure cookie"
		}
		t.Run(name, func(t *testing.T) {
			rec, tokens := serve(t, http.MethodGet, "/api/users/me", 20*time.Minute, secure)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
			}
			cookies := sessionCookies(rec)
			if len(cookies) != 1 {
				t.Fatalf("got %d session cookies, want 1", len(cookies))
			}
			c := cookies[0]
			if c.MaxAge != int(time.Hour.Seconds()) {
				t.Errorf("MaxAge = %d, want %d", c.MaxAge, int(time.Hour.Seconds()))
			}
			if !c.HttpOnly {
				t.Errorf("cookie is not HttpOnly")
			}
			if c.Secure != secure {
				t.Errorf("Secure = %v, want %v (the handler's CookieSecure setting)", c.Secure, secure)
			}
			sess, err := tokens.Parse(c.Value)
			if err != nil {
				t.Fatalf("renewed token does not parse: %v", err)
			}
			if left := time.Until(sess.ExpiresAt); left < 59*time.Minute || left > time.Hour+time.Minute {
				t.Errorf("renewed token has %v left, want about 1 hour", left)
			}
		})
	}
}

func TestSessionNotRenewedWhenPlentyOfTimeLeft(t *testing.T) {
	rec, _ := serve(t, http.MethodGet, "/api/users/me", 50*time.Minute, false)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("Set-Cookie = %q, want none", got)
	}
}

func TestLogoutIsNeverRenewed(t *testing.T) {
	rec, _ := serve(t, http.MethodPost, "/api/auth/logout", 20*time.Minute, false)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 1 {
		t.Fatalf("got %d Set-Cookie headers %q, want exactly 1", len(got), got)
	}
	c := sessionCookies(rec)
	if len(c) != 1 {
		t.Fatalf("got %d session cookies, want 1", len(c))
	}
	if c[0].MaxAge >= 0 || c[0].Value != "" {
		t.Errorf("cookie = {MaxAge: %d, Value: %q}, want it cleared", c[0].MaxAge, c[0].Value)
	}
}

func TestRenewalDoesNotLetAnInvalidSessionIn(t *testing.T) {
	r := chi.NewRouter()
	tokens := auth.NewTokenService(secret, time.Hour)
	r.Group(routes.GetRoutes(routes.Handlers{
		Auth:   &authhandlers.Handler{Store: fakeAuthStore{}, Tokens: tokens},
		Users:  &users.Handler{Store: fakeUsersStore{}},
		Tokens: tokens,
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/users/me", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "not-a-token"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("Set-Cookie = %q, want none", got)
	}
}
