package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/mux"
	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
	"github.com/meiking/tidb-elasticsearch-service/pkg/repository"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service"
	"github.com/meiking/tidb-elasticsearch-service/pkg/utils"
)

// CountHandler handles count requests
type CountHandler struct {
	countService service.CountService
}

// NewCountHandler creates a new CountHandler instance
func NewCountHandler(countService service.CountService) *CountHandler {
	return &CountHandler{countService: countService}
}

// ServeHTTP processes the count request
func (h *CountHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Elastic-Product", "Elasticsearch")

	// 1. Parse request body
	var req es.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body: failed to parse JSON"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// 2. Extract required credentials and dbname from request body
	username := req.Username
	password := req.Password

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

	// 3. Validate required fields
	if username == "" || password == "" || dbname == "" {
		http.Error(w, `{"error": "missing required fields: username, password, or project_routing (dbname)"}`, http.StatusBadRequest)
		return
	}

	// 4. Get TiDB client from cache (or create new)
	db, err := repository.TiDBCache.GetClient(username, password, dbname)
	if err != nil {
		log.Printf("TiDB client error: %v", err)
		http.Error(w, `{"error": "failed to connect to TiDB: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// 6. Record start time for "took" metric
	startTime := time.Now()

	// 7. Execute count via service layer
	count, err := h.countService.Count(r.Context(), db, table, &useIndex, req)
	if err != nil {
		log.Printf("Count service error: %v", err)
		http.Error(w, `{"error": "failed to process count request"}`, http.StatusInternalServerError)
		return
	}

	// 8. Prepare response with "took" time (milliseconds)
	response := es.CountResponse{
		Count: count,
		Took:  int(time.Since(startTime).Milliseconds()),
	}

	// 9. Return response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding count response: %v", err)
		http.Error(w, `{"error": "failed to send count response"}`, http.StatusInternalServerError)
	}
}
