package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var testSecret = []byte("test-secret-that-is-at-least-32-bytes")

// t0 is a whole-second, fixed login time so token claims (second precision) round-trip exactly.
var t0 = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

// newSvc returns a one-hour service whose clock reads *at.
func newSvc(at *time.Time) *TokenService {
	svc := NewTokenService(testSecret, time.Hour)
	svc.now = func() time.Time { return *at }
	return svc
}

// signClaims builds a token by hand so tests can pick any login and expiry time.
// A zero loginAt leaves out auth_time.
func signClaims(t *testing.T, method jwt.SigningMethod, key any, id uuid.UUID, loginAt, expiresAt time.Time) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub": id.String(),
		"iss": issuer,
		"iat": loginAt.Unix(),
		"exp": expiresAt.Unix(),
	}
	if !loginAt.IsZero() {
		claims["auth_time"] = loginAt.Unix()
	}
	signed, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signed
}

func hs256(t *testing.T, id uuid.UUID, loginAt, expiresAt time.Time) string {
	t.Helper()
	return signClaims(t, jwt.SigningMethodHS256, testSecret, id, loginAt, expiresAt)
}

func TestIssueAndParse(t *testing.T) {
	now := t0
	svc := newSvc(&now)
	want := uuid.New()

	token, err := svc.Issue(want)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	got, err := svc.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.UserID != want {
		t.Fatalf("user id = %v, want %v", got.UserID, want)
	}
	if !got.LoginAt.Equal(t0) {
		t.Fatalf("LoginAt = %v, want %v", got.LoginAt, t0)
	}
	if wantExp := t0.Add(time.Hour); !got.ExpiresAt.Equal(wantExp) {
		t.Fatalf("ExpiresAt = %v, want %v", got.ExpiresAt, wantExp)
	}
}

func TestParseRejects(t *testing.T) {
	svc := NewTokenService(testSecret, time.Hour)
	id := uuid.New()
	now := time.Now().Truncate(time.Second)

	expired, _ := NewTokenService(testSecret, -time.Minute).Issue(id)
	otherSecret, _ := NewTokenService([]byte("a-different-secret-also-32-bytes!!"), time.Hour).Issue(id)
	noneAlg := signClaims(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, id, now, now.Add(time.Hour))
	noAuthTime := hs256(t, id, time.Time{}, now.Add(time.Hour))

	tests := map[string]string{
		"garbage":            "not-a-token",
		"expired":            expired,
		"wrong secret":       otherSecret,
		"alg none (forgery)": noneAlg,
		"missing auth_time":  noAuthTime,
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Parse(token)
			if !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestRenew(t *testing.T) {
	id := uuid.New()

	t.Run("31 minutes left gives no renewal", func(t *testing.T) {
		now := t0.Add(29 * time.Minute)
		svc := newSvc(&now)
		sess := mustParse(t, svc, hs256(t, id, t0, t0.Add(time.Hour)))
		token, _, ok, err := svc.Renew(sess)
		if err != nil || ok || token != "" {
			t.Fatalf("Renew = (%q, ok=%v, err=%v), want no renewal", token, ok, err)
		}
	})

	t.Run("exactly 30 minutes left gives no renewal (less than 30 is due)", func(t *testing.T) {
		now := t0.Add(30 * time.Minute)
		svc := newSvc(&now)
		sess := mustParse(t, svc, hs256(t, id, t0, t0.Add(time.Hour)))
		if _, _, ok, err := svc.Renew(sess); err != nil || ok {
			t.Fatalf("Renew ok=%v err=%v, want no renewal", ok, err)
		}
	})

	t.Run("29 minutes left renews for 1 hour", func(t *testing.T) {
		now := t0.Add(31 * time.Minute)
		svc := newSvc(&now)
		sess := mustParse(t, svc, hs256(t, id, t0, t0.Add(time.Hour)))
		token, ttl, ok, err := svc.Renew(sess)
		if err != nil || !ok {
			t.Fatalf("Renew ok=%v err=%v, want renewal", ok, err)
		}
		if ttl != time.Hour {
			t.Fatalf("ttl = %v, want 1h", ttl)
		}
		got := mustParse(t, svc, token)
		if want := now.Add(time.Hour); !got.ExpiresAt.Equal(want) {
			t.Fatalf("new ExpiresAt = %v, want %v", got.ExpiresAt, want)
		}
	})

	t.Run("renewed token keeps the original login time", func(t *testing.T) {
		now := t0.Add(31 * time.Minute)
		svc := newSvc(&now)
		sess := mustParse(t, svc, hs256(t, id, t0, t0.Add(time.Hour)))
		token, _, ok, err := svc.Renew(sess)
		if err != nil || !ok {
			t.Fatalf("Renew ok=%v err=%v, want renewal", ok, err)
		}
		got := mustParse(t, svc, token)
		if !got.LoginAt.Equal(t0) {
			t.Fatalf("LoginAt = %v, want %v", got.LoginAt, t0)
		}
		if got.UserID != id {
			t.Fatalf("UserID = %v, want %v", got.UserID, id)
		}
	})

	t.Run("near the 7-day limit the new token is capped at 15 minutes", func(t *testing.T) {
		now := t0.Add(7*24*time.Hour - 15*time.Minute)
		svc := newSvc(&now)
		sess := mustParse(t, svc, hs256(t, id, t0, now.Add(10*time.Minute)))
		token, ttl, ok, err := svc.Renew(sess)
		if err != nil || !ok {
			t.Fatalf("Renew ok=%v err=%v, want renewal", ok, err)
		}
		if ttl != 15*time.Minute {
			t.Fatalf("ttl = %v, want 15m", ttl)
		}
		got := mustParse(t, svc, token)
		if want := t0.Add(MaxSessionAge); !got.ExpiresAt.Equal(want) {
			t.Fatalf("new ExpiresAt = %v, want %v", got.ExpiresAt, want)
		}
	})

	t.Run("no renewal when the token already ends at the 7-day limit", func(t *testing.T) {
		now := t0.Add(MaxSessionAge - 10*time.Minute)
		svc := newSvc(&now)
		sess := mustParse(t, svc, hs256(t, id, t0, t0.Add(MaxSessionAge)))
		token, _, ok, err := svc.Renew(sess)
		if err != nil || ok || token != "" {
			t.Fatalf("Renew = (%q, ok=%v, err=%v), want no renewal", token, ok, err)
		}
	})
}

func mustParse(t *testing.T, svc *TokenService, token string) Session {
	t.Helper()
	sess, err := svc.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return sess
}

func TestRenewSession(t *testing.T) {
	id := uuid.New()
	now := t0.Add(31 * time.Minute) // a token issued at t0 has 29 minutes left
	svc := newSvc(&now)

	due := hs256(t, id, t0, t0.Add(time.Hour))
	notDue := hs256(t, id, t0.Add(30*time.Minute), t0.Add(90*time.Minute))
	expired := hs256(t, id, t0.Add(-2*time.Hour), t0.Add(-time.Hour))
	otherSecret := signClaims(t, jwt.SigningMethodHS256, []byte("a-different-secret-also-32-bytes!!"), id, t0, t0.Add(time.Hour))
	noneAlg := signClaims(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, id, t0, t0.Add(time.Hour))
	noAuthTime := hs256(t, id, time.Time{}, t0.Add(time.Hour))

	tests := []struct {
		name      string
		cookie    string // empty means no cookie
		wantRenew bool
	}{
		{"no cookie", "", false},
		{"garbage token", "nope", false},
		{"not due", notDue, false},
		{"expired token is not renewed", expired, false},
		{"bad signature is not renewed", otherSecret, false},
		{"alg none is not renewed", noneAlg, false},
		{"missing auth_time is not renewed", noAuthTime, false},
		{"due renewal sets a new cookie", due, true},
	}
	for _, secure := range []bool{false, true} {
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				calls := 0
				var setBeforeNext bool
				rec := httptest.NewRecorder()
				h := RenewSession(svc, secure)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					setBeforeNext = rec.Header().Get("Set-Cookie") != ""
				}))
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				if tc.cookie != "" {
					req.AddCookie(&http.Cookie{Name: CookieName, Value: tc.cookie})
				}
				h.ServeHTTP(rec, req)

				if calls != 1 {
					t.Fatalf("next handler called %d times, want 1", calls)
				}
				var got *http.Cookie
				for _, c := range rec.Result().Cookies() {
					if c.Name == CookieName {
						got = c
					}
				}
				if !tc.wantRenew {
					if got != nil {
						t.Fatalf("unexpected Set-Cookie %v", got)
					}
					return
				}
				if got == nil {
					t.Fatal("expected a renewed cookie")
				}
				if !setBeforeNext {
					t.Fatal("cookie was not set before the next handler ran")
				}
				if got.MaxAge != 3600 {
					t.Fatalf("MaxAge = %d, want 3600", got.MaxAge)
				}
				if got.SameSite != http.SameSiteStrictMode || !got.HttpOnly || got.Path != "/" || got.Secure != secure {
					t.Fatalf("cookie attrs = SameSite %v HttpOnly %v Path %q Secure %v", got.SameSite, got.HttpOnly, got.Path, got.Secure)
				}
				sess := mustParse(t, svc, got.Value)
				if !sess.LoginAt.Equal(t0) || sess.UserID != id {
					t.Fatalf("renewed session = %+v, want login %v user %v", sess, t0, id)
				}
			})
		}
	}
}

func TestRequireAuth(t *testing.T) {
	svc := NewTokenService(testSecret, time.Hour)
	id := uuid.New()
	valid, _ := svc.Issue(id)

	var seen uuid.UUID
	protected := RequireAuth(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = UserIDFrom(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	tests := []struct {
		name   string
		cookie *http.Cookie
		want   int
	}{
		{"no cookie", nil, http.StatusUnauthorized},
		{"bad token", &http.Cookie{Name: CookieName, Value: "nope"}, http.StatusUnauthorized},
		{"valid token", &http.Cookie{Name: CookieName, Value: valid}, http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.cookie != nil {
				req.AddCookie(tc.cookie)
			}
			rec := httptest.NewRecorder()
			protected.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
	if seen != id {
		t.Fatalf("handler saw user %v, want %v", seen, id)
	}
}

func TestCookiesAreStrict(t *testing.T) {
	for _, secure := range []bool{false, true} {
		set := httptest.NewRecorder()
		SetTokenCookie(set, "tok", time.Hour, secure)
		clear := httptest.NewRecorder()
		ClearTokenCookie(clear, secure)

		for name, rec := range map[string]*httptest.ResponseRecorder{"set": set, "clear cookie": clear} {
			t.Run(name, func(t *testing.T) {
				cookies := rec.Result().Cookies()
				if len(cookies) != 1 {
					t.Fatalf("got %d cookies, want 1", len(cookies))
				}
				c := cookies[0]
				if c.Name != CookieName || c.SameSite != http.SameSiteStrictMode || !c.HttpOnly || c.Path != "/" || c.Secure != secure {
					t.Fatalf("cookie = name %q SameSite %v HttpOnly %v Path %q Secure %v", c.Name, c.SameSite, c.HttpOnly, c.Path, c.Secure)
				}
			})
		}
	}
}
