package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds zen's persisted settings.
type Config struct {
	EnvDir        string `json:"env_dir"`
	DefaultPython string `json:"default_python"`
}

var cfgDir string

func init() {
	d, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		d = filepath.Join(home, ".config")
	}
	cfgDir = filepath.Join(d, "zen")
}

// Path returns the config file path.
func Path() string {
	return filepath.Join(cfgDir, "config.json")
}

// Default returns a Config with default values.
func Default() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		EnvDir:        filepath.Join(home, ".zen"),
		DefaultPython: "python3",
	}
}

// Load reads the config from disk, falling back to defaults.
func Load() *Config {
	cfg := Default()
	data, err := os.ReadFile(Path())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, cfg)
	// Expand ~ in paths
	if len(cfg.EnvDir) > 1 && cfg.EnvDir[:2] == "~/" {
		home, _ := os.UserHomeDir()
		cfg.EnvDir = filepath.Join(home, cfg.EnvDir[2:])
	}
	return cfg
}

// Save writes the config to disk.
func Save(cfg *Config) error {
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(), data, 0o644)
}

// Get returns a config value by key.
func (c *Config) Get(key string) (string, bool) {
	switch key {
	case "env_dir":
		return c.EnvDir, true
	case "default_python":
		return c.DefaultPython, true
	default:
		return "", false
	}
}

// Set updates a config value by key. Returns false for unknown keys.
func (c *Config) Set(key, value string) bool {
	switch key {
	case "env_dir":
		c.EnvDir = value
	case "default_python":
		c.DefaultPython = value
	default:
		return false
	}
	return true
}

// Keys returns all valid config key names.
func Keys() []string {
	return []string{"env_dir", "default_python"}
}
