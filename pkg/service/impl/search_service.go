package impl

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/meiking/tidb-elasticsearch-service/pkg/config"
	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service/converter"
	"golang.org/x/sync/errgroup"
)

// SearchServiceImpl implements SearchService interface
type SearchServiceImpl struct {
}

// NewSearchService creates a new SearchServiceImpl instance
func NewSearchService(cfg *config.Config) service.SearchService {
	return &SearchServiceImpl{}
}

// Search executes the search query using the provided TiDB client
func (s *SearchServiceImpl) Search(ctx context.Context, db *sql.DB, index string, useIndex *string, req es.SearchRequest) (*es.SearchResponse, error) {
	starting := time.Now()

	// Execute count and rows queries concurrently using errgroup
	var count int64
	var rows *sql.Rows

	g := new(errgroup.Group)

	// Count query
	g.Go(func() error {
		sqlStr, args, err := converter.ConvertCountToSQL(ctx, index, useIndex, req)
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
		sql, args, err := converter.ConvertSearchToSQL(ctx, index, useIndex, req)
		if err != nil {
			return errors.Join(errors.New("failed to convert query to SQL"), err)
		}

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
