package config

import (
	"os"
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

func TestSaveAndLoadActiveFont(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	in := AppConfig{
		CachedFonts: []string{"FiraCode.zip"},
		ActiveFont:  &ActiveFont{Archive: "FiraCode.zip", Face: "FiraCodeNerdFont-Regular.ttf", Hash: "abc"},
		VerifyHash:  true,
	}
	if err := Save(cfgPath, in); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.ActiveFont == nil || *got.ActiveFont != *in.ActiveFont || !got.VerifyHash {
		t.Fatalf("unexpected loaded config: %+v", got)
	}
}

// An old config.json without the active-font fields must keep loading.
func TestLoadLegacyConfig(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"cachedFonts":["A.zip"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(got.CachedFonts) != 1 || got.CachedFonts[0] != "A.zip" || got.ActiveFont != nil || got.VerifyHash {
		t.Fatalf("unexpected legacy config: %+v", got)
	}
}
