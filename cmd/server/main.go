package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/meiking/tidb-elaticsearch-service/pkg/config"
	"github.com/meiking/tidb-elaticsearch-service/pkg/repository"
	"github.com/meiking/tidb-elaticsearch-service/pkg/router"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service/impl"
	"github.com/meiking/tidb-elaticsearch-service/pkg/tidb"
)

func main() {
	// Load the application configuration
	cfg := config.Load()

	// Create a TiDB client instance
	tidbClient, err := tidb.NewClient(&cfg.TiDB)
	if err != nil {
		log.Fatalf("Failed to create TiDB client: %v", err)
	}
	defer tidbClient.Close()
	log.Println("Successfully connected to TiDB")

	// Create a repository instance
	repo := repository.NewTiDBRepository(tidbClient)

	// Create service instances
	searchService := impl.NewSearchService(repo)
	countService := impl.NewCountService(repo)

	// Create a router with registered routes
	r := router.NewRouter(searchService, countService)

	// Create an HTTP server
	srv := &http.Server{
		Addr:    cfg.HTTP.Port,
		Handler: r,
	}

	// Start the HTTP server in a separate goroutine
	go func() {
		log.Printf("Server started on port %s", cfg.HTTP.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Set up a signal channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down the server...")

	// Create a context with a timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
