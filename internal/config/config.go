package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	// Server
	Port string

	// External APIs
	LocationBaseURL string
	NWSBaseURL      string
	NWSUserAgent    string

	// HTTP client behavior
	HTTPTimeout    time.Duration
	RequestTimeout time.Duration
	MaxRetries     int

	// Cache
	CacheTTL         time.Duration
	StaleWindow      time.Duration
	PrefetchInterval time.Duration
}

func Load() Config {
	return Config{
		Port: getEnv("PORT", "5001"),

		LocationBaseURL: getEnv(
			"LOCATION_BASE_URL",
			"https://locations.patch3s.dev/api",
		),
		NWSBaseURL: getEnv(
			"NWS_BASE_URL",
			"https://api.weather.gov",
		),

		// NWS requires meaningful User-Agent
		NWSUserAgent: getEnv(
			"NWS_USER_AGENT",
			"(weather-service, you@example.com)",
		),

		HTTPTimeout:    getEnvDuration("HTTP_TIMEOUT_SECONDS", 5*time.Second),
		RequestTimeout: getEnvDuration("REQUEST_TIMEOUT_SECONDS", 12*time.Second),
		MaxRetries:     getEnvInt("MAX_RETRIES", 3),

		CacheTTL:         getEnvDuration("CACHE_TTL_SECONDS", 120*time.Second),
		StaleWindow:      getEnvDuration("STALE_WINDOW_SECONDS", 60*time.Second),
		PrefetchInterval: getEnvDuration("PREFETCH_INTERVAL_SECONDS", 30*time.Second),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return time.Duration(i) * time.Second
		}
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
