// Package config provides environment variable loading.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	minPortValue          int           = 1
	maxPortValue          int           = 65535
	defaultPort           string        = "8080"
	defaultConnectTimeout string        = "10s"
	minTimeout            time.Duration = 5 * time.Second
	maxTimeout            time.Duration = 30 * time.Second
)

type Config struct {
	Port              string
	DatabaseURL       string
	APIKey            string
	DBConnectTimeout  time.Duration
	APIConnectTimeout time.Duration
}

func ParseTimeout(timeoutObject *string, found bool) (time.Duration, error) {
	if !found {
		*timeoutObject = defaultConnectTimeout
	}

	parsedTimeout, err := time.ParseDuration(*timeoutObject)

	if err != nil {
		return 0, fmt.Errorf("cannot parse DB_CONNECT_TIMEOUT: %w", err)
	} else if minTimeout > parsedTimeout || parsedTimeout > maxTimeout {
		return 0, fmt.Errorf("invalid DB_CONNECT_TIMEOUT value")
	}

	return parsedTimeout, nil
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

	apiKey, _ := os.LookupEnv("FILMS_API_KEY")

	dbTimeout, found := os.LookupEnv("DB_CONNECT_TIMEOUT")
	parsedDBTimeout, err := ParseTimeout(&dbTimeout, found)

	if err != nil {
		return Config{}, fmt.Errorf("timeout parsing failed: %w", err)
	}

	apiTimeout, found := os.LookupEnv("API_TIMEOUT")
	parsedAPITimeout, err := ParseTimeout(&apiTimeout, found)

	if err != nil {
		return Config{}, fmt.Errorf("timeout parsing failed: %w", err)
	}

	cfg.Port = port
	cfg.DatabaseURL = databaseURL
	cfg.APIKey = apiKey
	cfg.DBConnectTimeout = parsedDBTimeout
	cfg.APIConnectTimeout = parsedAPITimeout

	return cfg, nil
}
