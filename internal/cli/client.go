package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
	"github.com/alienpingu/lacard/internal/platform/buildinfo"
)

const defaultAPIURL = "http://localhost:8080"

type globalOptions struct {
	url        string
	token      string
	configPath string
	json       bool
}

type storedConfig struct {
	URL   string `json:"url"`
	Token string `json:"token,omitempty"`
}

func (o *globalOptions) configFile() (string, error) {
	if o.configPath != "" {
		return expandHome(o.configPath)
	}
	if path := os.Getenv("LACARD_CONFIG"); path != "" {
		return expandHome(path)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config directory: %w", err)
	}
	return filepath.Join(dir, "lacard", "config.json"), nil
}

func (o *globalOptions) client(requireToken bool) (*apiclient.Client, string, storedConfig, error) {
	return o.buildClient(requireToken, "", requireToken)
}

// clientWithToken builds a client from an explicit token, such as an HTTP
// Authorization header. Stored tokens are used only when allowStored is true.
func (o *globalOptions) clientWithToken(token string, allowStored bool) (*apiclient.Client, string, storedConfig, error) {
	return o.buildClient(false, token, allowStored)
}

func (o *globalOptions) buildClient(requireToken bool, overrideToken string, allowStored bool) (*apiclient.Client, string, storedConfig, error) {
	path, err := o.configFile()
	if err != nil {
		return nil, "", storedConfig{}, err
	}
	stored, err := loadConfig(path)
	if err != nil {
		return nil, "", storedConfig{}, err
	}

	baseURL := firstNonEmpty(o.url, os.Getenv("LACARD_URL"), stored.URL, defaultAPIURL)
	token := overrideToken
	if token == "" && allowStored {
		token = firstNonEmpty(o.token, os.Getenv("LACARD_TOKEN"), stored.Token)
	}
	if requireToken && token == "" {
		return nil, "", storedConfig{}, fmt.Errorf(
			"not logged in: run `lacard auth login --url %s` or set LACARD_TOKEN", baseURL,
		)
	}

	client, err := apiclient.New(apiclient.Config{
		BaseURL:   baseURL,
		Token:     token,
		UserAgent: "lacard-cli/" + buildinfo.Version,
	})
	if err != nil {
		return nil, "", storedConfig{}, err
	}
	return client, path, stored, nil
}

func (o *globalOptions) requireClient() (*apiclient.Client, error) {
	client, _, _, err := o.client(true)
	return client, err
}

func loadConfig(path string) (storedConfig, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return storedConfig{}, nil
	}
	if err != nil {
		return storedConfig{}, fmt.Errorf("read config: %w", err)
	}
	var cfg storedConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return storedConfig{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg, nil
}

func saveConfig(path string, cfg storedConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	defer func() { _ = file.Close() }()
	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("secure config: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func expandHome(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expand home directory: %w", err)
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~")), nil
	}
	return path, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func jsonOutput(cmd *cobra.Command, value any) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func requireYes(cmd *cobra.Command) error {
	yes, err := cmd.Flags().GetBool("yes")
	if err != nil {
		return err
	}
	if !yes {
		return errors.New("refusing to delete without --yes")
	}
	return nil
}
