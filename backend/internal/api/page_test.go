package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParsePageRequest(t *testing.T) {
	tests := []struct {
		query      string
		wantOK     bool
		wantPage   int
		wantSize   int
		wantOffset int
	}{
		{"", true, 1, 20, 0},
		{"?page=3&pageSize=10", true, 3, 10, 20},
		{"?pageSize=100", true, 1, 100, 0},
		{"?page=0", false, 0, 0, 0},
		{"?page=-1", false, 0, 0, 0},
		{"?page=abc", false, 0, 0, 0},
		{"?page=1.5", false, 0, 0, 0},
		{"?pageSize=0", false, 0, 0, 0},
		{"?pageSize=101", false, 0, 0, 0},
		{"?page=99999999999", false, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			pr, ok := ParsePageRequest(rec, httptest.NewRequest(http.MethodGet, "/"+tt.query, nil))

			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v (body %s)", ok, tt.wantOK, rec.Body.String())
			}
			if !ok {
				if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"INVALID_PAGINATION"`) {
					t.Errorf("got %d %s, want 400 INVALID_PAGINATION", rec.Code, rec.Body.String())
				}
				return
			}
			if pr.Page != tt.wantPage || pr.PageSize != tt.wantSize || pr.Offset() != tt.wantOffset || pr.Limit() != tt.wantSize {
				t.Errorf("got page=%d size=%d offset=%d, want %d %d %d", pr.Page, pr.PageSize, pr.Offset(), tt.wantPage, tt.wantSize, tt.wantOffset)
			}
		})
	}
}

func TestNewPageTotalPages(t *testing.T) {
	tests := []struct{ total, size, want int }{
		{0, 20, 0},
		{1, 20, 1},
		{20, 20, 1},
		{21, 20, 2},
		{42, 20, 3},
	}
	for _, tt := range tests {
		got := NewPage([]item{}, PageRequest{Page: 1, PageSize: tt.size}, tt.total).TotalPages
		if got != tt.want {
			t.Errorf("total=%d size=%d: TotalPages = %d, want %d", tt.total, tt.size, got, tt.want)
		}
	}
}

func TestWritePage(t *testing.T) {
	rec := httptest.NewRecorder()
	WritePage(rec, []item(nil), PageRequest{Page: 5, PageSize: 20}, 42)

	assertResponse(t, rec, http.StatusOK,
		`{"result":{"items":[],"page":5,"pageSize":20,"totalItems":42,"totalPages":3}}`)
}
