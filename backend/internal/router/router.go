package router

import (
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
	setUpRoutes(r, h)
	if docsEnabled {
		r.Group(docs.Routes)
	}
	return r
}

func setUpRoutes(r chi.Router, h routes.Handlers) {
	r.Group(routes.GetRoutes(h))
}
