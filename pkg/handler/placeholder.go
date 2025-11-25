package handler

import "net/http"

// PlaceholderHandler handles HTTP requests for unimplemented endpoints
type PlaceholderHandler struct{}

// NewPlaceholderHandler creates a new instance of PlaceholderHandler
func NewPlaceholderHandler() *PlaceholderHandler {
	return &PlaceholderHandler{}
}

// ServeHTTP returns a 501 Not Implemented response
func (h *PlaceholderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	http.Error(w, `{"error": "This endpoint is not implemented yet"}`, http.StatusNotImplemented)
}
