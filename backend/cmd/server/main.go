package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/config"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/dataaccess"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/database"
	authhandlers "github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/auth"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/handlers/users"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/router"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/routes"
)

// API docs: swag reads the @ comments here and on each handler and writes
// internal/docs/swagger.json. How it is regenerated is described in
// internal/docs/docs.go.
//
//	@title			CVWO Forum API
//	@version		0.1.0
//	@description	Backend API for the CVWO 2027 web forum.
//	@description	Auth: register and login set an httpOnly access_token cookie holding a JWT. Protected routes read that cookie; there is no Authorization header, and browsers block pages from setting cookies, so Authorize cannot help. Call POST /auth/login on this page first: it is served from the same origin, so the browser sends the cookie on later requests by itself.
//	@description	Responses: success is { "result": T } where T is an object or a list (never null); errors are { "errorCode": "SOME_CODE", "errorMessage": "..." }. Switch on errorCode, not on the message.
//	@BasePath		/api
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer db.Close()

	// Composition root: every dependency is built once, here, and passed down.
	userStore := dataaccess.NewUserStore(db)
	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.TokenTTL)
	r := router.Setup(routes.Handlers{
		Auth:   &authhandlers.Handler{Store: userStore, Tokens: tokens, CookieSecure: cfg.CookieSecure},
		Users:  &users.Handler{Store: userStore},
		Tokens: tokens,
	}, cfg.DocsEnabled)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Listening on http://localhost:%s", cfg.Port)
	if cfg.DocsEnabled {
		log.Printf("API docs at http://localhost:%s/docs", cfg.Port)
	}
	log.Fatal(srv.ListenAndServe())
}
