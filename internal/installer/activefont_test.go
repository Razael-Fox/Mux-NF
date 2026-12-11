package installer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func TestActiveFontMatchesZipStreams(t *testing.T) {
	dir := t.TempDir()

	fontBytes := []byte("FAKE-FONT-BYTES\x00\x01\x02fake ttf contents")
	otherBytes := []byte("a completely different font")

	// Active installed font (Termux ~/.termux/font.ttf).
	termuxDir := filepath.Join(dir, ".termux")
	if err := os.MkdirAll(termuxDir, 0o755); err != nil {
		t.Fatal(err)
	}
	activePath := filepath.Join(termuxDir, "font.ttf")
	if err := os.WriteFile(activePath, fontBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	// Cached archive containing the same font among other faces.
	activeZip := filepath.Join(dir, "FiraCode.zip")
	createTestZip(t, activeZip, map[string]string{
		"FiraCodeNerdFont-Bold.ttf":    string(otherBytes),
		"FiraCodeNerdFont-Regular.ttf": string(fontBytes),
		"README.md":                    "not a font",
	})
	// A cached archive with a different font.
	otherZip := filepath.Join(dir, "Meslo.zip")
	createTestZip(t, otherZip, map[string]string{
		"MesloLGS-Regular.ttf": string(otherBytes),
	})

	if !ActiveFontMatchesZip(activeZip, activePath) {
		t.Fatal("expected the archive with byte-identical font to match")
	}
	if ActiveFontMatchesZip(otherZip, activePath) {
		t.Fatal("did not expect a different font to match")
	}
	if ActiveFontMatchesZip(activeZip, filepath.Join(dir, "nope.ttf")) {
		t.Fatal("missing active font must not match")
	}
	if ActiveFontMatchesZip(filepath.Join(dir, "nope.zip"), activePath) {
		t.Fatal("missing zip must not match")
	}

	// Empty active font is never a match.
	empty := filepath.Join(termuxDir, "empty.ttf")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if ActiveFontMatchesZip(activeZip, empty) {
		t.Fatal("empty active font must not match")
	}
}

func TestActiveFontPathsTermuxOnly(t *testing.T) {
	dir := t.TempDir()
	termuxDir := filepath.Join(dir, ".termux")
	dest := filepath.Join(termuxDir, "font.ttf")

	got := ActiveFontPaths(platform.Config{Platform: platform.Termux, FontDest: dest})
	if len(got) < 1 || got[0] != dest {
		t.Fatalf("expected font.ttf first, got %v", got)
	}
	foundOtf := false
	for _, p := range got {
		if p == filepath.Join(termuxDir, "font.otf") {
			foundOtf = true
		}
	}
	if !foundOtf {
		t.Fatalf("expected font.otf sibling candidate, got %v", got)
	}

	if p := ActiveFontPaths(platform.Config{Platform: platform.Linux, FontDest: "/x"}); len(p) != 0 {
		t.Fatalf("non-Termux should have no active paths, got %v", p)
	}
	if p := ActiveFontPaths(platform.Config{Platform: platform.Termux}); len(p) != 0 {
		t.Fatalf("empty FontDest should have no active paths, got %v", p)
	}
}

func TestActiveCachedZipsTermuxOnly(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	termuxDir := filepath.Join(dir, ".termux")
	if err := os.MkdirAll(termuxDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fontBytes := []byte("real font bytes")
	if err := os.WriteFile(filepath.Join(termuxDir, "font.ttf"), fontBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	createTestZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{"FiraCode-Regular.ttf": string(fontBytes)})
	createTestZip(t, filepath.Join(cache, "Meslo.zip"), map[string]string{"Meslo.ttf": "other"})

	cfg := platform.Config{Platform: platform.Termux, FontDest: filepath.Join(termuxDir, "font.ttf"), CacheDir: cache}
	active := ActiveCachedZips(cfg, cache, []string{"FiraCode.zip", "Meslo.zip"})
	if !active["FiraCode.zip"] || active["Meslo.zip"] {
		t.Fatalf("expected only FiraCode.zip active, got %v", active)
	}

	// Non-Termux: nothing marked active.
	cfg.Platform = platform.Linux
	if got := ActiveCachedZips(cfg, cache, []string{"FiraCode.zip"}); len(got) != 0 {
		t.Fatalf("non-Termux should mark nothing active, got %v", got)
	}
}

func TestFindActiveFontReturnsArchiveFaceAndHash(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	termuxDir := filepath.Join(dir, ".termux")
	if err := os.MkdirAll(termuxDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fontBytes := []byte("active font bytes")
	if err := os.WriteFile(filepath.Join(termuxDir, "font.ttf"), fontBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	createTestZip(t, filepath.Join(cache, "Meslo.zip"), map[string]string{"Meslo.ttf": "other"})
	createTestZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{
		"FiraCodeNerdFont-Bold.ttf":    "bold",
		"FiraCodeNerdFont-Regular.ttf": string(fontBytes),
	})

	cfg := platform.Config{Platform: platform.Termux, FontDest: filepath.Join(termuxDir, "font.ttf")}
	archive, face, hash, ok := FindActiveFont(cfg, cache, []string{"Meslo.zip", "FiraCode.zip"})
	if !ok || archive != "FiraCode.zip" || face != "FiraCodeNerdFont-Regular.ttf" {
		t.Fatalf("unexpected identity: %s %s %s %v", archive, face, hash, ok)
	}
	if got, ok := EntryHash(filepath.Join(cache, "FiraCode.zip"), face); !ok || got != hash {
		t.Fatalf("EntryHash mismatch: %q %v, want %q", got, ok, hash)
	}

	// Non-Termux has no single active font.
	cfg.Platform = platform.Linux
	if _, _, _, ok := FindActiveFont(cfg, cache, []string{"FiraCode.zip"}); ok {
		t.Fatal("non-Termux must not find an active font")
	}
}
