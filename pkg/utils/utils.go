package utils

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/meiking/tidb-elasticsearch-service/pkg/config"
)

var globalCfg *config.Config

// InitUtils initializes utility with config (loads cache salt)
func InitUtils(cfg *config.Config) {
	globalCfg = cfg
}

// GenerateCacheKey generates cache key via SHA256 + salt (simple & secure)
// Logic: salt + username + "|||" + password + "|||" + dbname → SHA256 → hex string
func GenerateCacheKey(username, password, dbname string) (string, error) {
	if globalCfg == nil || globalCfg.Cache.Salt == "" {
		return "", errors.New("utils not initialized or cache salt missing")
	}

	data := fmt.Sprintf("%s|||%s|||%s|||%s", globalCfg.Cache.Salt, username, password, dbname)

	// SHA256 hash (irreversible, fixed-length)
	hash := sha256.Sum256([]byte(data))

	return hex.EncodeToString(hash[:]), nil
}

// ParseBasicAuth parses Authorization: Basic <token> header to username and password
// Returns username, password, nil on success; empty strings and error on failure
func ParseBasicAuth(r *http.Request) (string, string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", "", errors.New("authorization header missing")
	}

	// Check if header starts with "Basic " prefix
	if !strings.HasPrefix(authHeader, "Basic ") {
		return "", "", errors.New("invalid authorization scheme (only Basic is supported)")
	}

	// Extract and decode base64 token
	base64Token := strings.TrimPrefix(authHeader, "Basic ")
	decodedBytes, err := base64.StdEncoding.DecodeString(base64Token)
	if err != nil {
		return "", "", errors.New("invalid base64 encoding in authorization header")
	}

	// Split into username and password (format: username:password)
	credentials := string(decodedBytes)
	parts := strings.SplitN(credentials, ":", 2) // Split on first colon (password may contain colons)
	if len(parts) != 2 {
		return "", "", errors.New("invalid credentials format (expected username:password)")
	}

	username := strings.TrimSpace(parts[0])
	password := strings.TrimSpace(parts[1])

	if username == "" || password == "" {
		return "", "", errors.New("username or password cannot be empty")
	}

	return username, password, nil
}

func JsonString(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(data)
}
