package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/gorilla/mux"
	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
	"github.com/meiking/tidb-elasticsearch-service/pkg/middleware"
	"github.com/meiking/tidb-elasticsearch-service/pkg/repository"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service"
	"github.com/meiking/tidb-elasticsearch-service/pkg/utils"
)

// SearchHandler handles search requests
type SearchHandler struct {
	searchService service.SearchService
}

// NewSearchHandler creates a new SearchHandler instance
func NewSearchHandler(searchService service.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

// ServeHTTP processes the search request
func (h *SearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	traceID := middleware.GetTraceID(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Elastic-Product", "Elasticsearch")

	indexRaw := mux.Vars(r)["index"]
	index, err := url.PathUnescape(indexRaw)
	if err != nil {
		http.Error(w, `{"error": "invalid index encoding"}`, http.StatusBadRequest)
		return
	}

	dbname, table, useIndex, err := utils.ExtractDBTableIndex(index)
	log.Printf("indexRaw: %v, index: %v, dbname: %v, table: %v, useIndex: %v", indexRaw, index, dbname, table, useIndex)
	if err != nil {
		http.Error(w, `{"error": "invalid index format, expected dbname.table_name"}`, http.StatusBadRequest)
		return
	}

	username, password, err := utils.ParseBasicAuth(r)
	if err != nil {
		log.Printf("[TRACE-ID: %s] Authentication failed | Error: %v", traceID, err)
		w.Header().Set("WWW-Authenticate", `Basic realm="TiDB Search Authentication"`)
		http.Error(w, fmt.Sprintf(`{"error": "authentication failed: %s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	// 2. Parse request body (get ProjectRouting/dbname and query)
	var req es.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[TRACE-ID: %s] Invalid request body | Error: %v", traceID, err)
		http.Error(w, `{"error": "invalid request body: failed to parse JSON"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// 3. Extract dbname from ProjectRouting (required)
	if dbname == "" {
		log.Printf("[TRACE-ID: %s] Bad request, not found dbname: %v", traceID, err)
		http.Error(w, `{"error": "missing required field: project_routing (dbname)"}`, http.StatusBadRequest)
		return
	}

	// 4. Get TiDB client from cache (key: username+password+dbname)
	db, err := repository.TiDBCache.GetClient(username, password, dbname)
	if err != nil {
		log.Printf("[TRACE-ID: %s] Failed to get TiDB client | Error: %v", traceID, err)
		http.Error(w, `{"error": "failed to connect to TiDB: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// 6. Execute search via service layer
	response, err := h.searchService.Search(r.Context(), db, table, &useIndex, req)
	if err != nil {
		log.Printf("Search service error: %v", err)
		http.Error(w, `{"error": "failed to process search request"}`, http.StatusInternalServerError)
		return
	}

	// 7. Return response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, `{"error": "failed to send response"}`, http.StatusInternalServerError)
	}
}
