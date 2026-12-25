package router

import (
	"net/http"
	"strings"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/docs"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/routes"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Setup(h routes.Handlers, docsEnabled bool) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer) // a panic in one request returns 500 instead of crashing the server
	// SameSite=Strict keeps the session cookie off requests from other sites,
	// but login, register and logout don't need that cookie, so another site
	// could still submit them from a hidden form. Reject unsafe-method
	// requests the browser marks as cross-origin.
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		api.WriteError(w, http.StatusForbidden, api.CodeCrossOriginRequest, "cross-origin request blocked")
	}))
	r.Use(protection.Handler)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		api.WriteError(w, http.StatusNotFound, api.CodeNotFound, "no such endpoint")
	})
	r.MethodNotAllowed(methodNotAllowed(r))
	setUpRoutes(r, h)
	if docsEnabled {
		r.Group(docs.Routes)
	}
	return r
}

func setUpRoutes(r chi.Router, h routes.Handlers) {
	r.Group(routes.GetRoutes(h))
}

// methodNotAllowed answers 405 with an Allow header. chi drops that header
// when a custom handler is set, so it is rebuilt by asking the root router
// which methods match the URL. The full URL.Path is used because inside a
// subrouter chi's own route path holds only the rest of the URL.
func methodNotAllowed(root chi.Router) http.HandlerFunc {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	return func(w http.ResponseWriter, req *http.Request) {
		var allowed []string
		for _, m := range methods {
			if root.Match(chi.NewRouteContext(), m, req.URL.Path) {
				allowed = append(allowed, m)
			}
		}
		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
		}
		api.WriteError(w, http.StatusMethodNotAllowed, api.CodeMethodNotAllowed, "method not allowed")
	}
}
