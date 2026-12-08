// Package config loads LaCard runtime configuration from environment variables.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the complete runtime configuration. Secrets are intentionally kept
// in memory only and are never logged.
type Config struct {
	HTTPAddr        string
	PublicURL       string
	DatabaseURL     string
	AutoMigrate     bool
	LogLevel        string
	LogFormat       string
	ShutdownTimeout time.Duration
	SessionTTL      time.Duration
	TokenTTL        time.Duration

	CentrifugoURL                string
	CentrifugoAPIKey             string
	CentrifugoTokenHMACSecret    string
	CentrifugoSubscriptionSecret string

	CookieSecure      bool
	AllowRegistration bool
}

// Load reads configuration from the environment, applies defaults, and
// validates the result. It fails fast so misconfiguration is caught at boot.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:                     env("LACARD_HTTP_ADDR", ":8080"),
		PublicURL:                    strings.TrimRight(env("LACARD_PUBLIC_URL", "http://localhost:8080"), "/"),
		DatabaseURL:                  os.Getenv("LACARD_DATABASE_URL"),
		LogLevel:                     env("LACARD_LOG_LEVEL", "info"),
		LogFormat:                    env("LACARD_LOG_FORMAT", "json"),
		CentrifugoURL:                strings.TrimRight(env("LACARD_CENTRIFUGO_URL", "http://centrifugo:8000"), "/"),
		CentrifugoAPIKey:             os.Getenv("LACARD_CENTRIFUGO_API_KEY"),
		CentrifugoTokenHMACSecret:    os.Getenv("LACARD_CENTRIFUGO_TOKEN_HMAC_SECRET"),
		CentrifugoSubscriptionSecret: os.Getenv("LACARD_CENTRIFUGO_SUBSCRIPTION_HMAC_SECRET"),
	}

	var err error
	if cfg.AutoMigrate, err = boolEnv("LACARD_AUTO_MIGRATE", false); err != nil {
		return Config{}, err
	}
	if cfg.CookieSecure, err = boolEnv("LACARD_COOKIE_SECURE", false); err != nil {
		return Config{}, err
	}
	if cfg.AllowRegistration, err = boolEnv("LACARD_ALLOW_REGISTRATION", true); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = durationEnv("LACARD_SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.SessionTTL, err = durationEnv("LACARD_SESSION_TTL", 30*24*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.TokenTTL, err = durationEnv("LACARD_TOKEN_TTL", 90*24*time.Hour); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks the invariants required to boot the API.
func (c Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("LACARD_DATABASE_URL is required")
	}
	if c.HTTPAddr == "" {
		return fmt.Errorf("LACARD_HTTP_ADDR must not be empty")
	}
	u, err := url.Parse(c.PublicURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("LACARD_PUBLIC_URL must be an absolute URL, got %q", c.PublicURL)
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("LACARD_SHUTDOWN_TIMEOUT must be positive")
	}
	if c.SessionTTL <= 0 {
		return fmt.Errorf("LACARD_SESSION_TTL must be positive")
	}
	if c.TokenTTL <= 0 {
		return fmt.Errorf("LACARD_TOKEN_TTL must be positive")
	}
	return nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string, fallback bool) (bool, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", key, err)
	}
	return b, nil
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration (e.g. 10s): %w", key, err)
	}
	return d, nil
}
