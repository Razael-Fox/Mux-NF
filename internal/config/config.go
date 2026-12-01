package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// AppConfig represents the persisted user profile backup.
type AppConfig struct {
	ActiveProfile *string  `json:"activeProfile"`
	CachedFonts   []string `json:"cachedFonts"`
}

// Save writes the profile configuration to disk as formatted JSON.
func Save(configFile string, cfg AppConfig) error {
	if err := os.MkdirAll(filepath.Dir(configFile), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0o644)
}

// Load reads the profile configuration from disk.
func Load(configFile string) (*AppConfig, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
