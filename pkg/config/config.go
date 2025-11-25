package config

import (
	"flag"
	"time"

	"github.com/spf13/pflag"
)

// Config holds application configuration
type Config struct {
	TiDB TiDBConfig
	HTTP HTTPConfig
}

// TiDBConfig holds TiDB connection configuration
type TiDBConfig struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// HTTPConfig holds HTTP server configuration
type HTTPConfig struct {
	Port string
}

// Load loads configuration from flags
func Load() *Config {
	// Define flags
	flag.String("tidb-dsn", "", "TiDB DSN (required: user:pass@tcp(host:port)/db?params)")
	flag.Int("tidb-max-open-conns", 10, "TiDB max open connections")
	flag.Int("tidb-max-idle-conns", 5, "TiDB max idle connections")
	flag.Duration("tidb-conn-max-lifetime", 30*time.Minute, "TiDB connection max lifetime")
	flag.String("http-port", ":8080", "HTTP server port")

	// Parse flags
	pflag.CommandLine.AddGoFlagSet(flag.CommandLine)
	pflag.Parse()

	return &Config{
		TiDB: TiDBConfig{
			DSN:             flag.Lookup("tidb-dsn").Value.String(),
			MaxOpenConns:    int(flag.Lookup("tidb-max-open-conns").Value.(flag.Getter).Get().(int)),
			MaxIdleConns:    int(flag.Lookup("tidb-max-idle-conns").Value.(flag.Getter).Get().(int)),
			ConnMaxLifetime: flag.Lookup("tidb-conn-max-lifetime").Value.(flag.Getter).Get().(time.Duration),
		},
		HTTP: HTTPConfig{
			Port: flag.Lookup("http-port").Value.String(),
		},
	}
}
