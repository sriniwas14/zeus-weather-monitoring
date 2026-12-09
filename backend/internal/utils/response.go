package utils

import (
	"net/http"

	json "github.com/goccy/go-json"
)

// ErrorResponse represents a standard JSON error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// WriteJSON encodes data as JSON and writes it with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// WriteError writes a JSON error payload with the given HTTP status code.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, ErrorResponse{Error: message})
}
