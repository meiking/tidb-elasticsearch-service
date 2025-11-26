package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"sync"

	_ "github.com/go-sql-driver/mysql"
	"github.com/meiking/tidb-elasticsearch-service/pkg/config"
	"github.com/meiking/tidb-elasticsearch-service/pkg/utils"
)

// TiDBCache manages concurrent-safe TiDB client connections for multiple (user+password+dbname) combinations
var TiDBCache = &tidbCache{
	cache: sync.Map{},
}

// tidbCache holds the connection pool cache and config
type tidbCache struct {
	cache sync.Map // key: string (SHA256 hex string), value: *sql.DB
	cfg   *config.Config
}

// InitTiDBCache initializes the cache with application config
func InitTiDBCache(cfg *config.Config) {
	TiDBCache.cfg = cfg
}

// GetClient retrieves or creates a TiDB client for the given (username+password+dbname)
func (c *tidbCache) GetClient(username, password, dbname string) (*sql.DB, error) {
	if c.cfg == nil {
		return nil, errors.New("tidb cache not initialized")
	}

	// Validate required parameters
	if username == "" || password == "" || dbname == "" {
		return nil, errors.New("username, password, and dbname (project_routing) are required")
	}

	// Generate cache key (SHA256 + salt, no PEM file needed)
	cacheKey, err := utils.GenerateCacheKey(username, password, dbname)
	if err != nil {
		return nil, errors.Join(errors.New("failed to generate cache key"), err)
	}

	// Check cache first
	if val, ok := c.cache.Load(cacheKey); ok {
		if db, ok := val.(*sql.DB); ok {
			return db, nil
		}
	}

	// Cache miss: create new client
	db, err := c.createClient(username, password, dbname)
	if err != nil {
		return nil, errors.Join(errors.New("failed to create TiDB client"), err)
	}

	// Store in cache
	c.cache.Store(cacheKey, db)
	return db, nil
}

// createClient creates a new TiDB connection pool with the given credentials and dbname
func (c *tidbCache) createClient(username, password, dbname string) (*sql.DB, error) {
	// Escape password to handle special characters (@, :, &, etc.)
	escapedPassword := url.QueryEscape(password)

	// Build TiDB DSN (Data Source Name)
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?parseTime=true&loc=Local",
		username,
		escapedPassword,
		c.cfg.TiDB.Host,
		dbname,
	)

	// Open database connection
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, errors.Join(errors.New("failed to open TiDB connection"), err)
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(c.cfg.TiDB.MaxOpenConns)
	db.SetMaxIdleConns(c.cfg.TiDB.MaxIdleConns)
	db.SetConnMaxLifetime(c.cfg.TiDB.ConnMaxLifetime)
	db.SetConnMaxIdleTime(c.cfg.TiDB.ConnMaxIdleTime)

	// Validate connection (ping TiDB)
	if err := db.Ping(); err != nil {
		_ = db.Close() // Clean up failed connection
		return nil, errors.Join(errors.New("failed to ping TiDB (invalid credentials or connection issue)"), err)
	}

	return db, nil
}
