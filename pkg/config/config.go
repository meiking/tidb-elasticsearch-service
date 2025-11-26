package config

import (
	"flag"
	"log"
	"time"

	"github.com/spf13/pflag"
)

// Config holds application configuration
type Config struct {
	TiDB struct {
		Host            string        // TiDB server address (host:port)
		MaxOpenConns    int           // Max open connections per (user+password+dbname)
		MaxIdleConns    int           // Max idle connections per (user+password+dbname)
		ConnMaxLifetime time.Duration // Connection max lifetime
		ConnMaxIdleTime time.Duration // Connection max idle time
	}
	Cache struct {
		Salt string // Salt for cache key generation (required, via flag)
	}
	HTTP struct {
		Port string // HTTP server port (e.g., :8080)
	}
}

// Load loads configuration from command-line flags
func Load() *Config {
	var cfg Config

	// TiDB basic configuration
	flag.StringVar(&cfg.TiDB.Host, "tidb-host", "127.0.0.1:4000", "TiDB server address (host:port)")

	// TiDB connection pool configuration
	flag.IntVar(&cfg.TiDB.MaxOpenConns, "tidb-max-open-conns", 20, "TiDB max open connections per (user+password+dbname)")
	flag.IntVar(&cfg.TiDB.MaxIdleConns, "tidb-max-idle-conns", 10, "TiDB max idle connections per (user+password+dbname)")
	flag.DurationVar(&cfg.TiDB.ConnMaxLifetime, "tidb-conn-max-lifetime", 1*time.Hour, "TiDB connection max lifetime")
	flag.DurationVar(&cfg.TiDB.ConnMaxIdleTime, "tidb-conn-max-idle-time", 30*time.Minute, "TiDB connection max idle time")

	// Cache salt (required: prevent rainbow table attack on hash)
	flag.StringVar(&cfg.Cache.Salt, "cache-salt", "", "Required: Salt for generating cache key (use a long random string)")

	// HTTP server port
	flag.StringVar(&cfg.HTTP.Port, "http-port", ":8080", "HTTP server port (e.g., :8080)")

	// Parse flags
	pflag.CommandLine.AddGoFlagSet(flag.CommandLine)
	pflag.Parse()

	// Validate required configuration
	if cfg.Cache.Salt == "" {
		log.Fatalf("Error: --cache-salt is required (use a long random string, e.g., 'sdf8923kjfd9023jfd0932')")
	}

	return &cfg
}
