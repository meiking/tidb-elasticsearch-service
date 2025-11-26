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
	allowedFields map[string][]string // Field whitelist (table -> allowed columns)
}

// NewCountService creates a new CountServiceImpl instance
func NewCountService(cfg *config.Config) service.CountService {
	// Initialize field whitelist (load from config for production use)
	allowedFields := make(map[string][]string)
	// Example: allowedFields["transaction_data"] = []string{"ts", "platform", "token0_address", "no_anchor", ...}
	return &CountServiceImpl{allowedFields: allowedFields}
}

// Count executes the count query and returns the number of matching documents
func (s *CountServiceImpl) Count(ctx context.Context, db *sql.DB, index string, req es.SearchRequest) (int64, error) {
	// Convert ES-style count query to TiDB SQL (SELECT COUNT(*))
	sqlStr, args, err := converter.ConvertCountToSQL(ctx, index, req)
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
