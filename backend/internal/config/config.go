// Package config loads the backend's runtime settings from environment
// variables. Keeping settings in the environment (not hard-coded) lets the same
// binary run in dev, CI, and production with different databases and secrets.
package config

import (
	"errors"
	"os"
)

// Config holds every setting the backend needs to run. It is loaded once at
// startup and passed down to the pieces that need it.
type Config struct {
	DatabaseURL  string // Postgres connection string, e.g. postgres://user:pass@host/db
	JWTSecret    string // Secret key used to sign & verify login tokens. Keep private.
	Port         string // TCP port the HTTP server listens on.
	AppTZ        string // IANA timezone name (e.g. "Asia/Kuala_Lumpur") for dates.
	AnthropicKey string // Claude API key for the AI assistant. Optional: blank disables /ai/ask.
}

// Load reads configuration from environment variables and validates it.
// DATABASE_URL and JWT_SECRET are mandatory — without them the app cannot run,
// so Load returns an error and the caller exits. PORT and APP_TZ fall back to
// sensible defaults when unset.
func Load() (Config, error) {
	c := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		Port:         envOr("PORT", "8080"),
		AppTZ:        envOr("APP_TZ", "Asia/Kuala_Lumpur"),
		AnthropicKey: os.Getenv("ANTHROPIC_API_KEY"),
	}
	// Fail loudly at startup rather than crashing mysteriously on first use.
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.JWTSecret == "" {
		return c, errors.New("JWT_SECRET is required")
	}
	return c, nil
}

// envOr returns the environment variable named key, or def when it is unset or
// empty. A small helper so optional settings can have defaults.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
