package api

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100 // stops ?pageSize=1000000 from dumping a whole table
)

// Page is the result of every paginated list endpoint:
//
//	{ "result": { "items": [...], "page": 1, "pageSize": 20, "totalItems": 42, "totalPages": 3 } }
//
// Asking for a page past the end is not an error: items is [] and the
// totals still tell the client where the last page is.
type Page[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page" example:"1"`      // 1-based
	PageSize   int `json:"pageSize" example:"20"` // what was asked for, not len(items)
	TotalItems int `json:"totalItems" example:"42"`
	TotalPages int `json:"totalPages" example:"3"`
}

// PageRequest is the validated ?page=&pageSize= of a list request.
type PageRequest struct {
	Page     int
	PageSize int
}

// Limit and Offset plug straight into SQL: LIMIT $1 OFFSET $2.
func (p PageRequest) Limit() int  { return p.PageSize }
func (p PageRequest) Offset() int { return (p.Page - 1) * p.PageSize }

// ParsePageRequest reads ?page= (default 1) and ?pageSize= (default 20, max
// 100). On bad input it writes a 400 and returns false; the handler should
// just return.
//
//	pr, ok := api.ParsePageRequest(w, r)
//	if !ok {
//		return
//	}
func ParsePageRequest(w http.ResponseWriter, r *http.Request) (PageRequest, bool) {
	q := r.URL.Query()

	page, err := intParam(q.Get("page"), 1)
	if err != nil || page < 1 {
		WriteError(w, http.StatusBadRequest, CodeInvalidPagination, "page must be a whole number of at least 1")
		return PageRequest{}, false
	}
	size, err := intParam(q.Get("pageSize"), DefaultPageSize)
	if err != nil || size < 1 || size > MaxPageSize {
		WriteError(w, http.StatusBadRequest, CodeInvalidPagination,
			fmt.Sprintf("pageSize must be a whole number from 1 to %d", MaxPageSize))
		return PageRequest{}, false
	}
	// A huge page would overflow OFFSET and surface as a 500 from Postgres.
	if page-1 > math.MaxInt32/size {
		WriteError(w, http.StatusBadRequest, CodeInvalidPagination, "page is too large")
		return PageRequest{}, false
	}
	return PageRequest{Page: page, PageSize: size}, true
}

func intParam(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}

// NewPage builds a Page from one page of rows and the total row count
// (SELECT COUNT(*) with the same WHERE clause). nil items become [].
func NewPage[T any](items []T, pr PageRequest, totalItems int) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{
		Items:      items,
		Page:       pr.Page,
		PageSize:   pr.PageSize,
		TotalItems: totalItems,
		TotalPages: (totalItems + pr.PageSize - 1) / pr.PageSize, // ceiling division; 0 when empty
	}
}

// WritePage sends 200 { "result": Page }.
func WritePage[T any](w http.ResponseWriter, items []T, pr PageRequest, totalItems int) {
	WriteSuccess(w, http.StatusOK, NewPage(items, pr, totalItems))
}
