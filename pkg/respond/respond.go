// Package respond provides helpers for writing consistent JSON HTTP responses.
package respond

import (
	"encoding/json"
	"net/http"
)

const maxBodyBytes = 1 << 20 // 1 MiB request body limit

// JSON writes a JSON response with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// OK writes a 200 JSON response.
func OK(w http.ResponseWriter, body interface{}) {
	JSON(w, http.StatusOK, body)
}

// Created writes a 201 JSON response.
func Created(w http.ResponseWriter, body interface{}) {
	JSON(w, http.StatusCreated, body)
}

// CursorPage holds metadata and items for keyset/cursor pagination.
type CursorPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	Limit      int    `json:"limit"`
}

// CursorPaginated writes an HTTP 200 response with cursor pagination metadata.
func CursorPaginated[T any](w http.ResponseWriter, items []T, nextCursor string, hasMore bool, limit int) {
	OK(w, CursorPage[T]{
		Items:      items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// Error writes a JSON error response: {"error": "<message>"}.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

// BadRequest writes a 400 JSON error.
func BadRequest(w http.ResponseWriter, message string) {
	Error(w, http.StatusBadRequest, message)
}

// Unauthorized writes a 401 JSON error.
func Unauthorized(w http.ResponseWriter, message string) {
	Error(w, http.StatusUnauthorized, message)
}

// Forbidden writes a 403 JSON error.
func Forbidden(w http.ResponseWriter, message string) {
	Error(w, http.StatusForbidden, message)
}

// NotFound writes a 404 JSON error.
func NotFound(w http.ResponseWriter, message string) {
	Error(w, http.StatusNotFound, message)
}

// InternalError writes a 500 JSON error.
func InternalError(w http.ResponseWriter) {
	Error(w, http.StatusInternalServerError, "an internal error occurred")
}

// DecodeJSON decodes JSON from the request body (with a 1 MiB size limit).
// Returns false and writes an appropriate error response if decoding fails.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		BadRequest(w, "invalid request body: "+err.Error())
		return false
	}
	return true
}

// StandardResponse represents a standard API response structure for Swagger.
type StandardResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ErrorResponse represents standard error structure.
type ErrorResponse struct {
	Error string `json:"error"`
}
