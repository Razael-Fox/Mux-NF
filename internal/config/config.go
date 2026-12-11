package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ActiveFont identifies the font applied on Termux: the cached archive it came
// from and the face (.ttf/.otf entry) inside it. Hash is the face's SHA-256 and
// is only checked on restore when VerifyHash is enabled.
type ActiveFont struct {
	Archive string `json:"archive"`
	Face    string `json:"face"`
	Hash    string `json:"hash,omitempty"`
}

// AppConfig represents the persisted user profile backup.
type AppConfig struct {
	CachedFonts   []string    `json:"cachedFonts"`
	ActiveFont    *ActiveFont `json:"activeFont,omitempty"`
	VerifyHash    bool        `json:"verifyHash"`
	LastBackupDir string      `json:"lastBackupDir,omitempty"`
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
