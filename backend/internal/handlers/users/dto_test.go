package users

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/api"
)

// decodeUpdateMe runs a body through the same steps as HandleUpdateMe, up to
// the point where it decides whether to write to the database.
func decodeUpdateMe(t *testing.T, body string) UpdateMeRequest {
	t.Helper()
	var req UpdateMeRequest
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/users/me", strings.NewReader(body))
	if !api.DecodeJSON(rec, r, &req) {
		t.Fatalf("DecodeJSON(%s) failed: %s", body, rec.Body.String())
	}
	if req.DisplayName.Set {
		req.normalise()
	}
	return req
}

func TestUpdateMeRequest(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantUpdate bool    // does the handler write display_name at all?
		wantValue  *string // what it writes; nil means NULL
	}{
		{"empty body leaves display name unchanged", `{}`, false, nil},
		{"null clears it", `{"displayName":null}`, true, nil},
		{"empty string clears it", `{"displayName":""}`, true, nil},
		{"blank clears it", `{"displayName":"   "}`, true, nil},
		{"value is trimmed and set", `{"displayName":"  Brandon  "}`, true, strPtr("Brandon")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := decodeUpdateMe(t, tt.body)
			if req.DisplayName.Set != tt.wantUpdate {
				t.Fatalf("Set = %v, want %v", req.DisplayName.Set, tt.wantUpdate)
			}
			got, want := req.DisplayName.Value, tt.wantValue
			if (got == nil) != (want == nil) || (got != nil && *got != *want) {
				t.Errorf("Value = %v, want %v", show(got), show(want))
			}
		})
	}
}

func TestUpdateMeRequestTooLong(t *testing.T) {
	req := decodeUpdateMe(t, `{"displayName":"`+strings.Repeat("a", 51)+`"}`)
	if err := req.validate(); err == nil {
		t.Error("validate accepted a 51-character display name")
	}
}

func strPtr(s string) *string { return &s }

func show(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return `"` + *p + `"`
}
