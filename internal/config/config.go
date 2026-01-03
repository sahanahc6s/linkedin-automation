package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App struct {
		Name        string `yaml:"name"`
		Environment string `yaml:"environment"`
	} `yaml:"app"`

	Browser struct {
		Headless     bool   `yaml:"headless"`
		WindowWidth  int    `yaml:"window_width"`
		WindowHeight int    `yaml:"window_height"`
		UserAgent    string `yaml:"user_agent"`
	} `yaml:"browser"`

	Limits struct {
		MaxConnectionsPerDay int `yaml:"max_connections_per_day"`
		MinDelaySeconds      int `yaml:"min_delay_seconds"`
		MaxDelaySeconds      int `yaml:"max_delay_seconds"`
	} `yaml:"limits"`

	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`

	State struct {
		Storage string `yaml:"storage"`
		Path    string `yaml:"path"`
	} `yaml:"state"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}
