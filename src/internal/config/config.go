package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultServerAddr = ":8080"
	defaultRedisAddr  = "localhost:6379"
	defaultSessionTTL = 24 * time.Hour
	defaultBcryptCost = 12
	minBcryptCost     = 4
	maxBcryptCost     = 31
)

// Config holds the runtime configuration loaded from the environment.
type Config struct {
	ServerAddr    string
	DatabaseURL   string
	RedisAddr     string
	RedisPassword string
	SessionTTL    time.Duration
	CookieSecure  bool
	BcryptCost    int
}

// Load reads configuration from environment variables and validates it.
func Load() (*Config, error) {
	cfg := &Config{
		ServerAddr:    getEnv("SERVER_ADDR", defaultServerAddr),
		DatabaseURL:   strings.TrimSpace(os.Getenv("DATABASE_URL")),
		RedisAddr:     getEnv("REDIS_ADDR", defaultRedisAddr),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("config: DATABASE_URL is required")
	}
	if cfg.ServerAddr == "" {
		return nil, errors.New("config: SERVER_ADDR must not be empty")
	}
	if cfg.RedisAddr == "" {
		return nil, errors.New("config: REDIS_ADDR must not be empty")
	}

	ttl, err := getDuration("SESSION_TTL", defaultSessionTTL)
	if err != nil {
		return nil, err
	}
	if ttl <= 0 {
		return nil, errors.New("config: SESSION_TTL must be positive")
	}
	cfg.SessionTTL = ttl

	secure, err := getBool("COOKIE_SECURE", true)
	if err != nil {
		return nil, err
	}
	cfg.CookieSecure = secure

	cost, err := getInt("BCRYPT_COST", defaultBcryptCost)
	if err != nil {
		return nil, err
	}
	if cost < minBcryptCost || cost > maxBcryptCost {
		return nil, fmt.Errorf("config: BCRYPT_COST must be between %d and %d", minBcryptCost, maxBcryptCost)
	}
	cfg.BcryptCost = cost

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("config: %s must be a valid duration (for example 24h): %w", key, err)
	}
	return value, nil
}

func getBool(key string, fallback bool) (bool, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return false, fmt.Errorf("config: %s must be a boolean (true/false): %w", key, err)
	}
	return value, nil
}

func getInt(key string, fallback int) (int, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("config: %s must be an integer: %w", key, err)
	}
	return value, nil
}
