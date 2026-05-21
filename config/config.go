package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
)

var (
	ErrNameRequired   = errors.New("config: 'name' is required")
	ErrMethodRequired = errors.New("config: 'method' is required")
	ErrURLRequired    = errors.New("config: 'url' is required")
	ErrInvalidURL     = errors.New("config: invalid URL")
)

type Config struct {
	Name           string            `json:"name"`
	Method         string            `json:"method"`
	URL            string            `json:"url"`
	Headers        map[string]string `json:"headers"`
	Body           string            `json:"body"`
	TimeoutSeconds int               `json:"timeout_seconds"`
	Thresholds     Thresholds        `json:"thresholds"`
}

type Thresholds struct {
	MinSuccessRate  float64 `json:"min_success_rate"`
	MaxP95LatencyMs float64 `json:"max_p95_latency_ms"`
}

// Load reads and validates a config file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config file %q: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid JSON in config file: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Name == "" {
		return ErrNameRequired
	}

	if cfg.Method == "" {
		return ErrMethodRequired
	}

	if cfg.URL == "" {
		return ErrURLRequired
	}

	if _, err := url.ParseRequestURI(cfg.URL); err != nil {
		return fmt.Errorf("%w %q: %w", ErrInvalidURL, cfg.URL, err)
	}

	return nil
}
