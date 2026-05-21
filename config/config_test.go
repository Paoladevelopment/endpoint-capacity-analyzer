package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	return path
}

func TestLoad_Valid(t *testing.T) {
	c := require.New(t)

	path := writeConfigFile(t, `{
		"name": "my-test",
		"method": "GET",
		"url": "http://example.com",
		"timeout_seconds": 10,
		"thresholds": {
			"min_success_rate": 0.95,
			"max_p95_latency_ms": 300
		}
	}`)

	cfg, err := Load(path)

	c.NoError(err)
	c.Equal("my-test", cfg.Name)
	c.Equal("GET", cfg.Method)
	c.Equal("http://example.com", cfg.URL)
	c.Equal(10, cfg.TimeoutSeconds)
	c.Equal(0.95, cfg.Thresholds.MinSuccessRate)
	c.Equal(300.0, cfg.Thresholds.MaxP95LatencyMs)
}

func TestLoad_FileNotFound(t *testing.T) {
	c := require.New(t)

	_, err := Load("nonexistent.json")

	c.Error(err)
	c.Contains(err.Error(), "cannot read config file")
}

func TestLoad_InvalidJSON(t *testing.T) {
	c := require.New(t)

	path := writeConfigFile(t, `{ not valid json }`)

	_, err := Load(path)

	c.Error(err)
	c.Contains(err.Error(), "invalid JSON")
}

func TestValidate_MissingName(t *testing.T) {
	c := require.New(t)

	cfg := &Config{Method: "GET", URL: "http://example.com"}
	err := validate(cfg)

	c.ErrorIs(err, ErrNameRequired)
}

func TestValidate_MissingMethod(t *testing.T) {
	c := require.New(t)

	cfg := &Config{Name: "test", URL: "http://example.com"}
	err := validate(cfg)

	c.ErrorIs(err, ErrMethodRequired)
}

func TestValidate_MissingURL(t *testing.T) {
	c := require.New(t)

	cfg := &Config{Name: "test", Method: "GET"}
	err := validate(cfg)

	c.ErrorIs(err, ErrURLRequired)
}

func TestValidate_InvalidURL(t *testing.T) {
	c := require.New(t)

	cfg := &Config{Name: "test", Method: "GET", URL: "not-a-url"}
	err := validate(cfg)

	c.True(errors.Is(err, ErrInvalidURL))
}

func TestValidate_Valid(t *testing.T) {
	c := require.New(t)

	cfg := &Config{
		Name:   "test",
		Method: "POST",
		URL:    "https://api.example.com/endpoint",
	}

	c.NoError(validate(cfg))
}
