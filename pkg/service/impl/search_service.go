package impl

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/meiking/tidb-elasticsearch-service/pkg/config"
	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
	"github.com/meiking/tidb-elasticsearch-service/pkg/middleware"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service/converter"
	"golang.org/x/sync/errgroup"
)

// SearchServiceImpl implements SearchService interface
type SearchServiceImpl struct {
	allowedFields map[string][]string // Field whitelist (from config)
}

// NewSearchService creates a new SearchServiceImpl instance
func NewSearchService(cfg *config.Config) service.SearchService {
	// Initialize field whitelist (adjust based on your config structure)
	allowedFields := make(map[string][]string)
	// Example: allowedFields["transaction_data"] = []string{"ts", "platform", "token0_address", ...}
	// Load from config or hardcode (recommended: load from config for flexibility)
	return &SearchServiceImpl{allowedFields: allowedFields}
}

// Search executes the search query using the provided TiDB client
func (s *SearchServiceImpl) Search(ctx context.Context, db *sql.DB, index string, req es.SearchRequest) (*es.SearchResponse, error) {
	traceID := middleware.GetTraceID(ctx)
	starting := time.Now()

	// Execute count and rows queries concurrently using errgroup
	var count int64
	var rows *sql.Rows

	g := new(errgroup.Group)

	// Count query
	g.Go(func() error {
		sqlStr, args, err := converter.ConvertCountToSQL(ctx, index, req)
		if err != nil {
			return errors.Join(errors.New("failed to convert count query to SQL"), err)
		}

		err = db.QueryRow(sqlStr, args...).Scan(&count)
		if err != nil {
			return errors.Join(errors.New("failed to execute count SQL query"), err)
		}
		return nil
	})

	// Rows query
	g.Go(func() error {
		sql, args, err := converter.ConvertSearchToSQL(ctx, index, req)
		if err != nil {
			return errors.Join(errors.New("failed to convert query to SQL"), err)
		}
		log.Printf("[TRACE-ID: %s] Query sql: %v", traceID, sql)

		rows, err = db.Query(sql, args...)
		if err != nil {
			return errors.Join(errors.New("failed to execute SQL query"), err)
		}
		return nil
	})

	// Wait for both queries to complete
	if err := g.Wait(); err != nil {
		if rows != nil {
			rows.Close()
		}
		return nil, err
	}
	defer rows.Close()

	// Convert SQL result to ES-style response
	return converter.ConvertRowsToSearchResponse(ctx, rows, count, int(time.Since(starting).Milliseconds()))
}
