package routes

import (
	"github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	authhandlers "github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/users"
	"github.com/go-chi/chi/v5"
)

// Handlers bundles every feature's handler so main wires them in one place.
type Handlers struct {
	Auth   *authhandlers.Handler
	Users  *users.Handler
	Tokens *auth.TokenService
}

func GetRoutes(h Handlers) func(r chi.Router) {
	requireAuth := auth.RequireAuth(h.Tokens)
	renewSession := auth.RenewSession(h.Tokens, h.Auth.CookieSecure)

	return func(r chi.Router) {
		r.Route("/api", func(r chi.Router) {
			// Public: you can't be logged in before logging in.
			r.Route("/auth", func(r chi.Router) {
				r.Post("/register", h.Auth.HandleRegister)
				r.Post("/login", h.Auth.HandleLogin)
				r.Post("/logout", h.Auth.HandleLogout)
			})

			// Everything else renews an active session, public reads included,
			// so someone who only browses is not logged out. Not on /auth: a
			// logout must not set the cookie again.
			r.Group(func(r chi.Router) {
				r.Use(renewSession)

				// Logged-in users only.
				r.Route("/users", func(r chi.Router) {
					r.Use(requireAuth)
					r.Get("/me", h.Users.HandleGetMe)
					r.Patch("/me", h.Users.HandleUpdateMe) // partial update: omitted fields are left unchanged
					// r.Get("/{userID}", h.Users.HandleGetByID) // TODO -- Determined if it is needed. If not, remove this route and the handler.
				})
			})
		})
	}
}
