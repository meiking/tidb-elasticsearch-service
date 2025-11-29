package impl

import (
	"context"
	"database/sql"
	"errors"

	"github.com/meiking/tidb-elasticsearch-service/pkg/config"
	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service"
	"github.com/meiking/tidb-elasticsearch-service/pkg/service/converter"
)

// CountServiceImpl implements the CountService interface
type CountServiceImpl struct {
}

// NewCountService creates a new CountServiceImpl instance
func NewCountService(cfg *config.Config) service.CountService {
	// Example: allowedFields["transaction_data"] = []string{"ts", "platform", "token0_address", "no_anchor", ...}
	return &CountServiceImpl{}
}

// Count executes the count query and returns the number of matching documents
func (s *CountServiceImpl) Count(ctx context.Context, db *sql.DB, index string, useIndex *string, req es.SearchRequest) (int64, error) {
	// Convert ES-style count query to TiDB SQL (SELECT COUNT(*))
	sqlStr, args, err := converter.ConvertCountToSQL(ctx, index, useIndex, req)
	if err != nil {
		return 0, errors.Join(errors.New("failed to convert count query to SQL"), err)
	}

	// Execute SQL count query
	var count int64
	err = db.QueryRow(sqlStr, args...).Scan(&count)
	if err != nil {
		return 0, errors.Join(errors.New("failed to execute count SQL query"), err)
	}

	return count, nil
}
