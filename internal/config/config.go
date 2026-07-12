// Package config manages Takumi's per-project configuration, stored under
// .takumi/config.yaml at the project root.
package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	dirName  = ".takumi"
	fileName = "config.yaml"
)

// Config is the root project configuration.
type Config struct {
	Version int      `yaml:"version"`
	Agents  []string `yaml:"agents"`
}

// Dir returns the .takumi directory path for a project root.
func Dir(root string) string {
	return filepath.Join(root, dirName)
}

// Path returns the config.yaml path for a project root.
func Path(root string) string {
	return filepath.Join(Dir(root), fileName)
}

// Default returns a fresh, empty configuration.
func Default() *Config {
	return &Config{Version: 1, Agents: []string{}}
}

// Load reads the configuration from root, returning a default configuration
// if none exists yet.
func Load(root string) (*Config, error) {
	data, err := os.ReadFile(Path(root))
	if os.IsNotExist(err) {
		return Default(), nil
	}
	if err != nil {
		return nil, err
	}

	cfg := Default()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes the configuration to root, creating .takumi if needed.
func Save(root string, cfg *Config) error {
	if err := os.MkdirAll(Dir(root), 0o755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(Path(root), data, 0o644)
}

// HasAgent reports whether the given agent name is already configured.
func (c *Config) HasAgent(name string) bool {
	for _, a := range c.Agents {
		if a == name {
			return true
		}
	}
	return false
}

// AddAgent registers an agent name, returning false if it was already present.
func (c *Config) AddAgent(name string) bool {
	if c.HasAgent(name) {
		return false
	}
	c.Agents = append(c.Agents, name)
	return true
}

// RemoveAgent unregisters an agent name, returning false if it was not present.
func (c *Config) RemoveAgent(name string) bool {
	for i, a := range c.Agents {
		if a == name {
			c.Agents = append(c.Agents[:i], c.Agents[i+1:]...)
			return true
		}
	}
	return false
}
