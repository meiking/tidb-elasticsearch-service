package handler

import (
	"log"
	"net/http"
)

// PlaceholderHandler handles HTTP requests for unimplemented endpoints
type PlaceholderHandler struct{}

// NewPlaceholderHandler creates a new instance of PlaceholderHandler
func NewPlaceholderHandler() *PlaceholderHandler {
	return &PlaceholderHandler{}
}

// ServeHTTP returns a 501 Not Implemented response
func (h *PlaceholderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for unimplemented endpoint: %v %s, with body: %v", r.Method, r.URL, r.Body)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Elastic-Product", "Elasticsearch")
	http.Error(w, `{"error": "This endpoint is not implemented yet"}`, http.StatusNotImplemented)
}
