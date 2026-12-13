package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
)

const maxBodyBytes = 1 << 20 // 1 MB

// DecodeJSON reads the request body into dst. If the body is unusable it writes
// a 400 (or 413) with a specific reason and returns false; the handler should
// just return. Unknown fields are rejected so a client cannot slip in fields
// the server never meant to accept.
//
//	if !api.DecodeJSON(w, r, &req) {
//		return
//	}
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	err := dec.Decode(dst)
	if err == nil && dec.More() {
		err = errTrailingData
	}
	if err == nil {
		return true
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, CodeBodyTooLarge,
			fmt.Sprintf("request body must be at most %d bytes", maxBodyBytes))
		return false
	}
	WriteError(w, http.StatusBadRequest, CodeInvalidRequestBody, decodeErrorMessage(err))
	return false
}

var errTrailingData = errors.New("trailing data")

// decodeErrorMessage turns a json decode error into a message that is safe and
// useful to show the client. It never echoes the raw Go error.
func decodeErrorMessage(err error) string {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF):
		return "request body is empty"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "request body is incomplete JSON"
	case errors.Is(err, errTrailingData):
		return "request body must contain a single JSON object"
	case errors.As(err, &syntaxErr):
		return fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset)
	case errors.As(err, &typeErr) && typeErr.Field != "":
		return fmt.Sprintf("field %q must be %s", typeErr.Field, jsonTypeName(typeErr.Type))
	case errors.As(err, &typeErr):
		return "request body must be " + jsonTypeName(typeErr.Type)
	}
	// encoding/json has no typed error for unknown fields; its message is
	// `json: unknown field "x"`, which names only the client's own input.
	const prefix = "json: unknown field "
	if msg := err.Error(); len(msg) > len(prefix) && msg[:len(prefix)] == prefix {
		return "unknown field " + msg[len(prefix):]
	}
	return "invalid JSON body"
}

// jsonTypeName names a Go type the way a JSON client thinks of it.
func jsonTypeName(t reflect.Type) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Slice, reflect.Array:
		return "an array"
	default:
		return "an object"
	}
}
