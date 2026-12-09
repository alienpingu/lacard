package config

import "testing"

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("LACARD_DATABASE_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected an error when LACARD_DATABASE_URL is empty")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("LACARD_DATABASE_URL", "postgres://localhost:5432/lacard")
	t.Setenv("LACARD_HTTP_ADDR", "")
	t.Setenv("LACARD_PUBLIC_URL", "")
	t.Setenv("LACARD_LOG_FORMAT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.PublicURL != "http://localhost:8080" {
		t.Errorf("PublicURL = %q, want http://localhost:8080", cfg.PublicURL)
	}
	if cfg.LogFormat != "json" {
		t.Errorf("LogFormat = %q, want json", cfg.LogFormat)
	}
}

func TestLoadRejectsRelativePublicURL(t *testing.T) {
	t.Setenv("LACARD_DATABASE_URL", "postgres://localhost:5432/lacard")
	t.Setenv("LACARD_PUBLIC_URL", "localhost:8080")

	if _, err := Load(); err == nil {
		t.Fatal("expected an error for a relative public URL")
	}
}

func TestLoadRejectsInvalidBoolean(t *testing.T) {
	t.Setenv("LACARD_DATABASE_URL", "postgres://localhost:5432/lacard")
	t.Setenv("LACARD_AUTO_MIGRATE", "sometimes")

	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an invalid boolean")
	}
}

func TestLoadOAuthProviderValidation(t *testing.T) {
	t.Setenv("LACARD_DATABASE_URL", "postgres://localhost:5432/lacard")
	t.Setenv("LACARD_OAUTH_GOOGLE_CLIENT_ID", "id")
	t.Setenv("LACARD_OAUTH_GOOGLE_CLIENT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("half-configured Google provider did not fail")
	}
	t.Setenv("LACARD_OAUTH_GOOGLE_CLIENT_ID", "")
	t.Setenv("LACARD_OAUTH_GITHUB_CLIENT_ID", "id")
	t.Setenv("LACARD_OAUTH_GITHUB_CLIENT_SECRET", "secret")
	t.Setenv("LACARD_OAUTH_STATE_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("enabled provider without state secret did not fail")
	}
	t.Setenv("LACARD_OAUTH_STATE_SECRET", "state")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.EnabledOAuthProviders()) != 1 || cfg.EnabledOAuthProviders()[0] != "github" {
		t.Fatalf("providers = %v", cfg.EnabledOAuthProviders())
	}
}
