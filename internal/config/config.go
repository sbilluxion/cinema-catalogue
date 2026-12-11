// Package config provides environment variable loading.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	minPortValue             int           = 1
	maxPortValue             int           = 65535
	defaultPort              string        = "8080"
	defaultDBConnectTimeout  string        = "10s"
	defaultAPIConnectTimeout string        = "10s"
	minDBTimeout             time.Duration = 5 * time.Second
	maxDBTimeout             time.Duration = 30 * time.Second
	minAPITimeout            time.Duration = 5 * time.Second
	maxAPITimeout            time.Duration = 30 * time.Second
)

type Config struct {
	Port              string
	DatabaseURL       string
	APIKey            string
	DBConnectTimeout  time.Duration
	APIConnectTimeout time.Duration
}

// Load reads and validates environment variables. Optional variables fall back to default values if not set.
func Load() (Config, error) {
	cfg := Config{}
	port, found := os.LookupEnv("PORT")

	if !found {
		port = defaultPort
	}

	if val, err := strconv.Atoi(port); err != nil {
		return Config{}, fmt.Errorf("invalid PORT field: %w", err)
	} else if minPortValue > val || val > maxPortValue {
		return Config{}, fmt.Errorf("invalid PORT value")
	}

	databaseURL, found := os.LookupEnv("DATABASE_URL")

	if !found {
		return Config{}, fmt.Errorf("environment variable DATABASE_URL is not set")
	}

	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL can't be an empty string")
	}

	timeout, found := os.LookupEnv("DB_CONNECT_TIMEOUT")

	if !found {
		timeout = defaultDBConnectTimeout
	}

	parsedTimeout, err := time.ParseDuration(timeout)

	if err != nil {
		return Config{}, fmt.Errorf("cannot parse DB_CONNECT_TIMEOUT: %w", err)
	} else if minDBTimeout > parsedTimeout || parsedTimeout > maxDBTimeout {
		return Config{}, fmt.Errorf("invalid DB_CONNECT_TIMEOUT value")
	}

	cfg.Port = port
	cfg.DatabaseURL = databaseURL
	cfg.DBConnectTimeout = parsedTimeout

	return cfg, nil
}
