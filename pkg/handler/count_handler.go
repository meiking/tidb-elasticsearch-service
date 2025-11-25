package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/meiking/tidb-elaticsearch-service/pkg/es"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service"
)

// CountHandler handles HTTP requests for count operations
type CountHandler struct {
	countService service.CountService
}

// NewCountHandler creates a new instance of CountHandler
func NewCountHandler(countService service.CountService) *CountHandler {
	return &CountHandler{
		countService: countService,
	}
}

// ServeHTTP processes the HTTP request and sends the response
func (h *CountHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	index := vars["index"]

	var req es.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Invalid request body: %v", err)
		http.Error(w, `{"error": "Invalid request body (JSON parsing failed)"}`, http.StatusBadRequest)
		return
	}

	response, err := h.countService.Count(index, req)
	if err != nil {
		log.Printf("Count service error: %v", err)
		http.Error(w, `{"error": "Failed to process the count request"}`, http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, `{"error": "Failed to send the response"}`, http.StatusInternalServerError)
	}
}
