package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type patchBody struct {
	Name Optional[string] `json:"name"`
}

func TestOptional(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantSet   bool
		wantValue *string
	}{
		{"absent", `{}`, false, nil},
		{"null", `{"name":null}`, true, nil},
		{"empty string", `{"name":""}`, true, ptr("")},
		{"value", `{"name":"a"}`, true, ptr("a")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got patchBody
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(tt.body))
			if !DecodeJSON(rec, req, &got) {
				t.Fatalf("DecodeJSON failed: %s", rec.Body.String())
			}
			if got.Name.Set != tt.wantSet {
				t.Errorf("Set = %v, want %v", got.Name.Set, tt.wantSet)
			}
			if !equalPtr(got.Name.Value, tt.wantValue) {
				t.Errorf("Value = %v, want %v", deref(got.Name.Value), deref(tt.wantValue))
			}
		})
	}
}

func TestOptionalWrongType(t *testing.T) {
	var got patchBody
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"name":123}`))
	if DecodeJSON(rec, req, &got) {
		t.Fatal("DecodeJSON accepted a number for a string field")
	}
	assertResponse(t, rec, http.StatusBadRequest,
		`{"errorCode":"INVALID_REQUEST_BODY","errorMessage":"field \"name\" must be a string"}`)
}

type twoFieldBody struct {
	Name  Optional[string] `json:"name"`
	Title Optional[string] `json:"title"`
}

// A wrong type in the second of two Optional fields names that field.
func TestOptionalWrongTypeSecondField(t *testing.T) {
	var got twoFieldBody
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"name":"a","title":123}`))
	if DecodeJSON(rec, req, &got) {
		t.Fatal("DecodeJSON accepted a number for a string field")
	}
	assertResponse(t, rec, http.StatusBadRequest,
		`{"errorCode":"INVALID_REQUEST_BODY","errorMessage":"field \"title\" must be a string"}`)
}

func ptr[T any](v T) *T { return &v }

func equalPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func deref(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return `"` + *p + `"`
}
