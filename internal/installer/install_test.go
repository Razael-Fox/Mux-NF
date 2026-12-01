package installer

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func createTestZip(t *testing.T, zipPath string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create entry %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("write entry %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
}

func TestInstallTermuxPicksRegularTTF(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "FiraCode.zip")
	fontDest := filepath.Join(dir, ".termux", "font.ttf")

	createTestZip(t, zipPath, map[string]string{
		"README.md":                     "readme",
		"FiraCodeNerdFont-Bold.ttf":     "bold-data",
		"FiraCodeNerdFont-Regular.ttf":  "regular-data",
		"FiraCodeNerdFont-Light.otf":    "light-data",
	})

	cfg := platform.Config{
		Platform: platform.Termux,
		FontDest: fontDest,
	}

	if err := Install(zipPath, cfg); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	got, err := os.ReadFile(fontDest)
	if err != nil {
		t.Fatalf("read installed font: %v", err)
	}
	if string(got) != "regular-data" {
		t.Fatalf("expected regular-data, got %q", string(got))
	}
}

func TestInstallDesktopCopiesAllFonts(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "Hack.zip")
	destDir := filepath.Join(dir, "fonts")

	createTestZip(t, zipPath, map[string]string{
		"LICENSE.txt":                "mit",
		"nested/Hack-Regular.ttf":    "ttf-data",
		"nested/Hack-Bold.otf":       "otf-data",
	})

	cfg := platform.Config{
		Platform: platform.MacOS,
		FontDest: destDir,
	}

	if err := Install(zipPath, cfg); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	if data, err := os.ReadFile(filepath.Join(destDir, "Hack-Regular.ttf")); err != nil || string(data) != "ttf-data" {
		t.Fatalf("expected Hack-Regular.ttf, err=%v", err)
	}
	if data, err := os.ReadFile(filepath.Join(destDir, "Hack-Bold.otf")); err != nil || string(data) != "otf-data" {
		t.Fatalf("expected Hack-Bold.otf, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(destDir, "LICENSE.txt")); !os.IsNotExist(err) {
		t.Fatalf("non-font file LICENSE.txt should not be extracted")
	}
}

func TestInstallEmptyFontArchiveFails(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "empty.zip")
	createTestZip(t, zipPath, map[string]string{
		"README.md": "no fonts here",
	})

	err := Install(zipPath, platform.Config{
		Platform: platform.Termux,
		FontDest: filepath.Join(dir, "font.ttf"),
	})
	if err == nil {
		t.Fatal("expected error for archive without font files")
	}
}
