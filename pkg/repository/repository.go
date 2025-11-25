package repository

import (
	"database/sql"
	"errors"

	"github.com/meiking/tidb-elaticsearch-service/pkg/tidb"
)

// Repository defines the interface for data access operations
type Repository interface {
	Query(sql string, args ...interface{}) (columns []string, rows []map[string]interface{}, err error)
	Count(sql string, args ...interface{}) (int64, error)
}

// TiDBRepository is an implementation of the Repository interface for TiDB
type TiDBRepository struct {
	db *sql.DB
}

// NewTiDBRepository creates a new instance of TiDBRepository
func NewTiDBRepository(tidbClient *tidb.Client) *TiDBRepository {
	return &TiDBRepository{
		db: tidbClient.DB(),
	}
}

// Query executes a SELECT query and returns the columns and rows
func (r *TiDBRepository) Query(sql string, args ...interface{}) (columns []string, rows []map[string]interface{}, err error) {
	rowsResult, err := r.db.Query(sql, args...)
	if err != nil {
		return nil, nil, errors.Join(errors.New("TiDB query execution failed"), err)
	}
	defer rowsResult.Close()

	columns, err = rowsResult.Columns()
	if err != nil {
		return nil, nil, errors.Join(errors.New("failed to retrieve columns"), err)
	}

	for rowsResult.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rowsResult.Scan(valuePtrs...); err != nil {
			return nil, nil, errors.Join(errors.New("failed to scan row"), err)
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			if values[i] == nil {
				row[col] = nil
				continue
			}
			switch v := values[i].(type) {
			case []byte:
				row[col] = string(v)
			default:
				row[col] = v
			}
		}

		rows = append(rows, row)
	}

	if err := rowsResult.Err(); err != nil {
		return nil, nil, errors.Join(errors.New("error iterating over rows"), err)
	}

	return columns, rows, nil
}

// Count executes a COUNT query and returns the count of rows
func (r *TiDBRepository) Count(sql string, args ...interface{}) (int64, error) {
	var count int64
	err := r.db.QueryRow(sql, args...).Scan(&count)
	if err != nil {
		return 0, errors.Join(errors.New("TiDB count query execution failed"), err)
	}
	return count, nil
}
