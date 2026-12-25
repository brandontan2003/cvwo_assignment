package auth

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	"github.com/google/uuid"
)

// CookieName is the httpOnly cookie that carries the login token. httpOnly
// means page JavaScript cannot read it, so an XSS bug cannot steal the token.
const CookieName = "access_token"

type contextKey struct{}

// RequireAuth rejects requests without a valid token and stores the caller's
// user ID in the request context for handlers to read with UserIDFrom.
func RequireAuth(tokens *TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(CookieName)
			if err != nil {
				api.WriteError(w, http.StatusUnauthorized, api.CodeNotLoggedIn, "not logged in")
				return
			}

			sess, err := tokens.Parse(cookie.Value)
			if err != nil {
				api.WriteError(w, http.StatusUnauthorized, api.CodeSessionExpired, "session expired, please log in again")
				return
			}

			ctx := context.WithValue(r.Context(), contextKey{}, sess.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RenewSession extends a valid session that is close to expiring by setting a
// fresh cookie before the next handler runs. It never rejects a request.
func RenewSession(tokens *TokenService, secure bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cookie, err := r.Cookie(CookieName); err == nil {
				if sess, err := tokens.Parse(cookie.Value); err == nil {
					token, ttl, ok, err := tokens.Renew(sess)
					if err != nil {
						log.Printf("renew session: %v", err)
					} else if ok {
						SetTokenCookie(w, token, ttl, secure)
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserIDFrom returns the authenticated user's ID. ok is false on routes that
// are not wrapped in RequireAuth.
func UserIDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(contextKey{}).(uuid.UUID)
	return id, ok
}

// SetTokenCookie stores the token in an httpOnly cookie.
func SetTokenCookie(w http.ResponseWriter, token string, ttl time.Duration, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
}

// ClearTokenCookie tells the browser to delete the cookie.
func ClearTokenCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
}
