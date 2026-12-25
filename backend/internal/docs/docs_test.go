package docs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestRoutes(t *testing.T) {
	r := chi.NewRouter()
	r.Group(Routes)

	tests := []struct {
		path, contentType, contains string
	}{
		{"/swagger.json", "application/json", `"swagger": "2.0"`},
		{"/docs", "text/html; charset=utf-8", `url: "/swagger.json"`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.contentType)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body does not contain %q", tt.contains)
			}
		})
	}
}

func TestSpecUsesCurrentUsernameRule(t *testing.T) {
	r := chi.NewRouter()
	r.Group(Routes)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger.json", nil))

	body := rec.Body.String()
	if !strings.Contains(body, "username must be 1-30 characters") {
		t.Errorf("spec does not contain the 1-30 character username example")
	}
	if strings.Contains(body, "3-30 characters") {
		t.Errorf("spec still contains the old 3-30 character username example")
	}
}

func TestSpecHasNoUserByIDPath(t *testing.T) {
	r := chi.NewRouter()
	r.Group(Routes)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger.json", nil))

	var spec struct {
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("spec is not JSON: %v", err)
	}
	if _, ok := spec.Paths["/users/me"]; !ok {
		t.Errorf("spec lost /users/me; paths = %v", len(spec.Paths))
	}
	if _, ok := spec.Paths["/users/{userID}"]; ok {
		t.Errorf("spec still lists /users/{userID}")
	}
}
