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
)

func main() {
	// 1. Load configuration
	cfg := config.Load()
	log.Printf("Configuration loaded successfully")

	// 2. Initialize utility (loads cache salt)
	utils.InitUtils(cfg)
	log.Printf("Utility initialized successfully (cache salt configured)")

	// 3. Initialize TiDB client cache
	repository.InitTiDBCache(cfg)
	log.Printf("TiDB cache initialized successfully")

	// 4. Initialize services and handlers
	searchService := impl.NewSearchService(cfg)
	searchHandler := handler.NewSearchHandler(searchService)

	countService := impl.NewCountService(cfg)
	countHandler := handler.NewCountHandler(countService)

	// 5. Configure router and apply middleware
	r := mux.NewRouter()

	// Apply unified middleware to ALL routes (order matters: middleware runs first)
	r.Use(middleware.UnifiedMiddleware())

	// Register routes (will be wrapped by middleware)
	r.Handle("/{index}/_search", searchHandler).Methods("POST", "GET", "OPTIONS") // Add OPTIONS for CORS preflight
	r.Handle("/{index}/_count", countHandler).Methods("POST", "GET", "OPTIONS")

	// 6. Start HTTP server
	log.Printf("Server starting on port %s", cfg.HTTP.Port)
	log.Printf("Middleware enabled: request logging, metrics, header setting, panic recovery")
	if err := http.ListenAndServe(cfg.HTTP.Port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
