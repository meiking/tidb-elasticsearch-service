package service

import (
	"context"
	"database/sql"

	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
)

// SearchService defines the interface for search operations
type SearchService interface {
	Search(ctx context.Context, db *sql.DB, index string, useIndex *string, req es.SearchRequest) (*es.SearchResponse, error)
}

// CountService defines the interface for count operations
type CountService interface {
	// Count returns the number of matching documents for the given query
	// db: TiDB client from cache (per user+password+dbname)
	// index: Target table name
	// req: Count request with query and credentials
	Count(ctx context.Context, db *sql.DB, index string, useIndex *string, req es.SearchRequest) (int64, error)
}
