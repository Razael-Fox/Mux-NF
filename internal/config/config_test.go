package config

import (
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "sub", "config.json")
	in := AppConfig{
		CachedFonts: []string{"FiraCode.zip", "Hack.zip"},
	}
	if err := Save(cfgPath, in); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(got.CachedFonts) != 2 || got.CachedFonts[0] != "FiraCode.zip" || got.CachedFonts[1] != "Hack.zip" {
		t.Fatalf("unexpected loaded config: %+v", got)
	}
}
