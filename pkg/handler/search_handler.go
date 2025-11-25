package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/meiking/tidb-elaticsearch-service/pkg/es"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service"
)

// SearchHandler handles HTTP requests for search operations
type SearchHandler struct {
	searchService service.SearchService
}

// NewSearchHandler creates a new instance of SearchHandler
func NewSearchHandler(searchService service.SearchService) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
	}
}

// ServeHTTP processes the HTTP request and sends the response
func (h *SearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	queryParams := r.URL.Query()
	var urlFrom, urlSize int
	var err error

	// Parse "from" from URL (default: 0 if not provided or invalid)
	if fromStr := queryParams.Get("from"); fromStr != "" {
		urlFrom, err = strconv.Atoi(fromStr)
		if err != nil {
			http.Error(w, `{"error": "invalid 'from' parameter: must be an integer"}`, http.StatusBadRequest)
			return
		}
	}

	// Parse "size" from URL (default: 10 if not provided or invalid)
	if sizeStr := queryParams.Get("size"); sizeStr != "" {
		urlSize, err = strconv.Atoi(sizeStr)
		if err != nil {
			http.Error(w, `{"error": "invalid 'size' parameter: must be an integer"}`, http.StatusBadRequest)
			return
		}
	}

	var req es.SearchRequest
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("Invalid request body: %v", err)
			http.Error(w, `{"error": "invalid request body (JSON parsing failed)"}`, http.StatusBadRequest)
			return
		}
	}

	from := max(urlFrom, req.From)
	size := max(urlSize, req.Size, 10)

	if from < 0 {
		http.Error(w, `{"error": "'from' parameter must be non-negative"}`, http.StatusBadRequest)
		return
	}
	if size < 0 || size > 1000 { // Limit size to prevent excessive results
		http.Error(w, `{"error": "'size' parameter must be between 0 and 1000"}`, http.StatusBadRequest)
		return
	}

	req.From = from
	req.Size = size

	start := time.Now()
	index := mux.Vars(r)["index"]
	response, err := h.searchService.Search(index, req)
	if err != nil {
		log.Printf("Search service error: %v", err)
		http.Error(w, `{"error": "failed to process search request"}`, http.StatusInternalServerError)
		return
	}
	response.Took = int(time.Since(start).Milliseconds())
	response.TimedOut = false
	response.Shards = es.ShardsInfo{
		Total:      1,
		Successful: 1,
		Skipped:    0,
		Failed:     0,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, `{"error": "failed to send response"}`, http.StatusInternalServerError)
	}
}
