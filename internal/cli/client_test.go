package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigRoundTripAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	if cfg, err := loadConfig(path); err != nil || cfg != (storedConfig{}) {
		t.Fatalf("load missing config = %#v, %v", cfg, err)
	}

	want := storedConfig{URL: "https://lacard.example.com", Token: "lacard_pat_secret"}
	if err := saveConfig(path, want); err != nil {
		t.Fatalf("save config: %v", err)
	}
	got, err := loadConfig(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if got != want {
		t.Fatalf("config = %#v, want %#v", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("config mode = %o, want 600", mode)
	}

	if err := saveConfig(path, storedConfig{URL: want.URL}); err != nil {
		t.Fatalf("save without token: %v", err)
	}
	got, err = loadConfig(path)
	if err != nil {
		t.Fatalf("reload config: %v", err)
	}
	if got.URL != want.URL || got.Token != "" {
		t.Fatalf("config after logout = %#v", got)
	}
}

func TestConfigUsesEnvironmentOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("LACARD_CONFIG", path)
	opts := &globalOptions{}
	got, err := opts.configFile()
	if err != nil {
		t.Fatalf("configFile: %v", err)
	}
	if got != path {
		t.Fatalf("configFile = %q, want %q", got, path)
	}

	opts.configPath = "~/lacard-test.json"
	got, err = opts.configFile()
	if err != nil {
		t.Fatalf("configFile with home: %v", err)
	}
	home, _ := os.UserHomeDir()
	if got != filepath.Join(home, "lacard-test.json") {
		t.Fatalf("configFile home = %q", got)
	}
}
