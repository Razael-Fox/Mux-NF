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
// It writes atomically (temp file + rename) so a crash mid-write never leaves a
// truncated config behind, which would brick backup/restore until manual delete.
func Save(configFile string, cfg AppConfig) error {
	dir := filepath.Dir(configFile)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, configFile); err != nil {
		return err
	}
	cleanup = false
	return nil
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
