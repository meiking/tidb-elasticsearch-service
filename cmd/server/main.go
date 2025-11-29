package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/meiking/tidb-elasticsearch-service/pkg/config"
	"github.com/meiking/tidb-elasticsearch-service/pkg/handler"
	"github.com/meiking/tidb-elasticsearch-service/pkg/middleware"
	"github.com/meiking/tidb-elasticsearch-service/pkg/repository"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service/impl"
	"github.com/meiking/tidb-elasticsearch-service/pkg/utils"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Load config
	cfg := config.Load()
	log.Printf("Configuration loaded successfully")

	// Init utils
	utils.InitUtils(cfg)
	log.Printf("Utility initialized successfully")

	// Init TiDB cache
	repository.InitTiDBCache(cfg)
	log.Printf("TiDB cache initialized successfully")

	// Init services/handlers
	searchService := impl.NewSearchService(cfg)
	searchHandler := handler.NewSearchHandler(searchService)

	countService := impl.NewCountService(cfg)
	countHandler := handler.NewCountHandler(countService)

	// Router config
	r := mux.NewRouter()

	// Expose Prometheus metrics endpoint (without middleware)
	r.Handle("/metrics", promhttp.Handler()).Methods("GET")
	log.Printf("Prometheus metrics endpoint exposed at /metrics")

	// Health check endpoint
	r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")
	log.Printf("Health check endpoint exposed at /healthz")

	// Apply middleware to business routes
	r.Use(middleware.UnifiedMiddleware())
	r.Handle("/{index}/_search", searchHandler).Methods("POST", "OPTIONS")
	r.Handle("/{index}/_count", countHandler).Methods("POST", "OPTIONS")

	// Start server
	log.Printf("Server starting on port %s", cfg.HTTP.Port)
	if err := http.ListenAndServe(cfg.HTTP.Port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
