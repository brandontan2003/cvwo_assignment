// Package api holds the JSON envelope every endpoint responds with, and the
// helpers that read request bodies and write responses.
//
//	success: { "result": T }                       T is an object or a list
//	error:   { "errorCode": "...", "errorMessage": "..." }
package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// SuccessResponse wraps every successful body. T is the resource itself, or a
// slice of them for list endpoints.
type SuccessResponse[T any] struct {
	Result T `json:"result"`
}

// ErrorResponse is every error body. ErrorCode is stable and meant for code
// (the frontend switches on it); ErrorMessage is for humans and may change.
type ErrorResponse struct {
	ErrorCode    ErrorCode `json:"errorCode" swaggertype:"string" example:"VALIDATION_FAILED"`
	ErrorMessage string    `json:"errorMessage" example:"username must be 3-30 characters"`
}

// WriteSuccess sends { "result": result }. For lists use WriteList, which
// never sends null.
func WriteSuccess[T any](w http.ResponseWriter, status int, result T) {
	write(w, status, SuccessResponse[T]{Result: result})
}

// WriteList sends { "result": [...] }. A nil slice becomes [], so the frontend
// can always call .map() without a null check.
func WriteList[T any](w http.ResponseWriter, status int, items []T) {
	if items == nil {
		items = []T{}
	}
	WriteSuccess(w, status, items)
}

// WriteError sends an error response. message is shown to the client, so never
// pass internal error text here: log it and use WriteInternalError instead.
func WriteError(w http.ResponseWriter, status int, code ErrorCode, message string) {
	write(w, status, ErrorResponse{ErrorCode: code, ErrorMessage: message})
}

// WriteInternalError logs err with context and sends a generic 500.
func WriteInternalError(w http.ResponseWriter, context string, err error) {
	log.Printf("%s: %v", context, err)
	WriteError(w, http.StatusInternalServerError, CodeInternalError, "internal server error")
}

// write encodes before sending anything, so an encoding failure becomes a
// proper 500 instead of a half-written response with the wrong status.
func write(w http.ResponseWriter, status int, body any) {
	raw, err := json.Marshal(body)
	if err != nil {
		log.Printf("encode response: %v", err)
		status = http.StatusInternalServerError
		raw = []byte(`{"errorCode":"INTERNAL_ERROR","errorMessage":"internal server error"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(raw, '\n')); err != nil {
		log.Printf("write response: %v", err)
	}
}
