// Tests for config
package config

import (
	"os"
	"testing"
	"time"
)

type expect struct {
	cfg   Config
	isErr bool
}

type testData struct {
	name              string
	port              string
	dbURL             string
	dbConnectTimeout  string
	apiConnectTimeout string
	apiKey            string
	expectation       expect
}

func prepairData(t *testing.T, key string, value string) {
	t.Setenv(key, "")

	if value == "" {
		os.Unsetenv(key)
		return
	}

	t.Setenv(key, value)
}

func TestLoad(t *testing.T) {
	tests := []testData{
		{
			name:              "default variables",
			port:              "",
			dbURL:             "dburl",
			dbConnectTimeout:  "",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg: Config{
					Port:              "8080",
					DatabaseURL:       "dburl",
					APIKey:            "",
					DBConnectTimeout:  10 * time.Second,
					APIConnectTimeout: 10 * time.Second,
				},
				isErr: false,
			},
		},
		{
			name:              "custom port",
			port:              "9090",
			dbURL:             "dburl",
			dbConnectTimeout:  "",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg: Config{
					Port:              "9090",
					DatabaseURL:       "dburl",
					APIKey:            "",
					DBConnectTimeout:  10 * time.Second,
					APIConnectTimeout: 10 * time.Second,
				},
				isErr: false,
			},
		},
		{
			name:              "negative port",
			port:              "-8080",
			dbURL:             "dburl",
			dbConnectTimeout:  "",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
		{
			name:              "too big port",
			port:              "90000",
			dbURL:             "dburl",
			dbConnectTimeout:  "",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
		{
			name:              "not digit port",
			port:              "a8gv3",
			dbURL:             "dburl",
			dbConnectTimeout:  "",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
		{
			name:              "missing dburl",
			port:              "",
			dbURL:             "",
			dbConnectTimeout:  "",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
		{
			name:              "too low db connection time",
			port:              "",
			dbURL:             "dburl",
			dbConnectTimeout:  "0s",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
		{
			name:              "too big db connection time",
			port:              "",
			dbURL:             "dburl",
			dbConnectTimeout:  "24h",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
		{
			name:              "custom db connection time",
			port:              "",
			dbURL:             "dburl",
			dbConnectTimeout:  "20s",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg: Config{
					Port:              "8080",
					DatabaseURL:       "dburl",
					APIKey:            "",
					DBConnectTimeout:  20 * time.Second,
					APIConnectTimeout: 10 * time.Second,
				},
				isErr: false,
			},
		},
		{
			name:              "not time db connection time",
			port:              "",
			dbURL:             "dburl",
			dbConnectTimeout:  "ada1231cas",
			apiKey:            "",
			apiConnectTimeout: "",
			expectation: expect{
				cfg:   Config{},
				isErr: true,
			},
		},
	}

	for _, data := range tests {
		t.Run(data.name, func(t *testing.T) {
			prepairData(t, "PORT", data.port)
			prepairData(t, "DATABASE_URL", data.dbURL)
			prepairData(t, "DB_CONNECT_TIMEOUT", data.dbConnectTimeout)
			prepairData(t, "FILMS_API_KEY", data.apiKey)
			prepairData(t, "API_TIMEOUT", data.apiConnectTimeout)

			cfg, err := Load()

			if err != nil && !data.expectation.isErr {
				t.Errorf("failed test on %v: %v", data.name, err)
			}

			if err == nil && data.expectation.isErr {
				t.Errorf("expected error on %v", data.name)
			}

			if cfg != data.expectation.cfg {
				t.Errorf("unexpected config variables on %v", data.name)
			}
		})
	}
}
