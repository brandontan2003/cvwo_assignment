package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var testSecret = []byte("test-secret-that-is-at-least-32-bytes")

func TestIssueAndParse(t *testing.T) {
	svc := NewTokenService(testSecret, time.Hour)
	want := uuid.New()

	token, err := svc.Issue(want)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	got, err := svc.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got != want {
		t.Fatalf("user id = %v, want %v", got, want)
	}
}

func TestParseRejects(t *testing.T) {
	svc := NewTokenService(testSecret, time.Hour)
	id := uuid.New()

	expired, _ := NewTokenService(testSecret, -time.Minute).Issue(id)
	otherSecret, _ := NewTokenService([]byte("a-different-secret-also-32-bytes!!"), time.Hour).Issue(id)
	noneAlg, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject: id.String(), Issuer: issuer, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	tests := map[string]string{
		"garbage":            "not-a-token",
		"expired":            expired,
		"wrong secret":       otherSecret,
		"alg none (forgery)": noneAlg,
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.Parse(token); err == nil {
				t.Fatal("expected token to be rejected")
			}
		})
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
