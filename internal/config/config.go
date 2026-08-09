package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime settings for the API process.
type Config struct {
	HTTPAddr           string
	DatabaseURL        string
	SalesBaseURL       string
	ServiceBaseURL     string
	StartEmbeddedMocks bool
	SalesMockAddr      string
	ServiceMockAddr    string
	UpstreamTimeout    time.Duration
	ShutdownTimeout    time.Duration
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		HTTPAddr:           getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:        getenv("DATABASE_URL", "postgres://keyloop:keyloop@localhost:5432/keyloop?sslmode=disable"),
		SalesBaseURL:       getenv("SALES_BASE_URL", "http://127.0.0.1:8081"),
		ServiceBaseURL:     getenv("SERVICE_BASE_URL", "http://127.0.0.1:8082"),
		StartEmbeddedMocks: getenvBool("START_EMBEDDED_MOCKS", true),
		SalesMockAddr:      getenv("SALES_MOCK_ADDR", ":8081"),
		ServiceMockAddr:    getenv("SERVICE_MOCK_ADDR", ":8082"),
		UpstreamTimeout:    getenvDuration("UPSTREAM_TIMEOUT", 2*time.Second),
		ShutdownTimeout:    getenvDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
