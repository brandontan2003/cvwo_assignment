package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type item struct {
	Name string `json:"name"`
}

func TestWriteSuccess(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteSuccess(rec, http.StatusCreated, item{Name: "a"})

	assertResponse(t, rec, http.StatusCreated, `{"result":{"name":"a"}}`)
}

func TestWriteList(t *testing.T) {
	tests := []struct {
		name  string
		items []item
		want  string
	}{
		{"nil slice becomes empty array", nil, `{"result":[]}`},
		{"empty slice", []item{}, `{"result":[]}`},
		{"items", []item{{"a"}, {"b"}}, `{"result":[{"name":"a"},{"name":"b"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteList(rec, http.StatusOK, tt.items)
			assertResponse(t, rec, http.StatusOK, tt.want)
		})
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusConflict, CodeUsernameTaken, "username taken")

	assertResponse(t, rec, http.StatusConflict, `{"errorCode":"USERNAME_TAKEN","errorMessage":"username taken"}`)
}

func TestWriteUnencodableFallsBackTo500(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteSuccess(rec, http.StatusOK, make(chan int)) // channels cannot be JSON-encoded

	assertResponse(t, rec, http.StatusInternalServerError, `{"errorCode":"INTERNAL_ERROR","errorMessage":"internal server error"}`)
}

func TestDecodeJSON(t *testing.T) {
	type req struct {
		Name string  `json:"name"`
		Age  int     `json:"age"`
		Nick *string `json:"nick"`
	}

	tests := []struct {
		name       string
		body       string
		wantOK     bool
		wantStatus int
		wantMsg    string
	}{
		{"valid", `{"name":"a","age":1}`, true, 0, ""},
		{"empty body", ``, false, 400, "request body is empty"},
		{"syntax error", `{"name":}`, false, 400, "malformed JSON at position 9"},
		{"incomplete", `{"name":"a"`, false, 400, "request body is incomplete JSON"},
		{"unknown field", `{"admin":true}`, false, 400, `unknown field "admin"`},
		{"wrong type", `{"age":"x"}`, false, 400, `field "age" must be a number`},
		{"wrong type through pointer", `{"nick":1}`, false, 400, `field "nick" must be a string`},
		{"not an object", `[1]`, false, 400, "request body must be an object"},
		{"two objects", `{"name":"a"}{"name":"b"}`, false, 400, "request body must contain a single JSON object"},
		{"too large", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, false, 413, "request body must be at most 1048576 bytes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var dst req
			ok := DecodeJSON(rec, r, &dst)

			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v (body %s)", ok, tt.wantOK, rec.Body.String())
			}
			if ok {
				if rec.Body.Len() != 0 {
					t.Errorf("wrote a response on success: %s", rec.Body.String())
				}
				return
			}
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), `"errorMessage":"`+jsonEscape(tt.wantMsg)+`"`) {
				t.Errorf("body = %s, want errorMessage %q", rec.Body.String(), tt.wantMsg)
			}
		})
	}
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != body {
		t.Errorf("body = %s, want %s", got, body)
	}
}

// jsonEscape mirrors how encoding/json writes a quote inside a string.
func jsonEscape(s string) string { return strings.ReplaceAll(s, `"`, `\"`) }
