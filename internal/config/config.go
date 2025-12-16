// ABOUTME: Configuration loading and validation for scribe.
// ABOUTME: Parses YAML config with stream definitions, chunk settings, and outputs.

package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Streams      []Stream `yaml:"streams"`
	ChunkSeconds int      `yaml:"chunk_seconds"`
	Model        string   `yaml:"model"`
	Outputs      []Output `yaml:"outputs"`
}

type Stream struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type Output struct {
	Type string `yaml:"type"`
	Path string `yaml:"path,omitempty"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	cfg.setDefaults()

	return &cfg, nil
}

func (c *Config) validate() error {
	if len(c.Streams) == 0 {
		return errors.New("config: at least one stream is required")
	}

	for i, s := range c.Streams {
		if s.Name == "" {
			return fmt.Errorf("config: stream %d missing name", i)
		}
		if s.URL == "" {
			return fmt.Errorf("config: stream %q missing url", s.Name)
		}
	}

	if c.Model == "" {
		return errors.New("config: model path is required")
	}

	if len(c.Outputs) == 0 {
		return errors.New("config: at least one output is required")
	}

	return nil
}

func (c *Config) setDefaults() {
	if c.ChunkSeconds == 0 {
		c.ChunkSeconds = 30
	}
}
