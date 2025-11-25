package tidb

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/meiking/tidb-elaticsearch-service/pkg/config"
)

// Client is a TiDB client wrapper
type Client struct {
	db *sql.DB
}

// NewClient creates a new TiDB client
func NewClient(cfg *config.TiDBConfig) (*Client, error) {
	if cfg.DSN == "" {
		return nil, errors.New("TiDB DSN is required")
	}

	// Open connection
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, err
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Client{db: db}, nil
}

// DB returns the underlying sql.DB instance
func (c *Client) DB() *sql.DB {
	return c.db
}

// Close closes the database connection
func (c *Client) Close() error {
	return c.db.Close()
}

// IsNotFoundError checks if an error is a TiDB "not found" error
func IsNotFoundError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
