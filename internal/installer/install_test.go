package installer

import (
	"archive/zip"
	"bytes"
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
		"README.md":                    "readme",
		"FiraCodeNerdFont-Bold.ttf":    "bold-data",
		"FiraCodeNerdFont-Regular.ttf": "regular-data",
		"FiraCodeNerdFont-Light.otf":   "light-data",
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
		"LICENSE.txt":             "mit",
		"nested/Hack-Regular.ttf": "ttf-data",
		"nested/Hack-Bold.otf":    "otf-data",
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

func TestListFontFilesFiltersAndSorts(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "FiraCode.zip")
	createTestZip(t, zipPath, map[string]string{
		"README.md":                            "readme",
		"FiraCodeNerdFont-Regular.ttf":         "regular",
		"FiraCodeNerdFont-Bold.otf":            "bold",
		"__MACOSX/._FiraCodeNerdFont-Bold.otf": "resource fork",
		"nested/FiraCodeNerdFont-Light.ttf":    "light",
	})

	files, err := ListFontFiles(zipPath)
	if err != nil {
		t.Fatalf("ListFontFiles failed: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 font files, got %d: %+v", len(files), files)
	}
	want := []string{
		"FiraCodeNerdFont-Bold.otf",
		"FiraCodeNerdFont-Light.ttf",
		"FiraCodeNerdFont-Regular.ttf",
	}
	for i, name := range want {
		if files[i].Name != name || files[i].Entry == "" || files[i].Size == 0 {
			t.Fatalf("unexpected entry %d: %+v", i, files[i])
		}
	}
}

func TestRecommendedEntryPrefersRegularTTF(t *testing.T) {
	files := []FontFile{
		{Entry: "a/Font-Bold.ttf", Name: "Font-Bold.ttf"},
		{Entry: "a/Font-Light.otf", Name: "Font-Light.otf"},
		{Entry: "a/Font-Regular.otf", Name: "Font-Regular.otf"},
	}
	if got := RecommendedEntry(files); got != "a/Font-Regular.otf" {
		t.Fatalf("expected regular otf, got %q", got)
	}

	files = append(files, FontFile{Entry: "a/Font-Regular.ttf", Name: "Font-Regular.ttf"})
	if got := RecommendedEntry(files); got != "a/Font-Regular.ttf" {
		t.Fatalf("expected regular ttf to win, got %q", got)
	}

	if got := RecommendedEntry(nil); got != "" {
		t.Fatalf("expected empty recommendation, got %q", got)
	}
}

func TestInstallSelectedTermuxAppliesChosenFile(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "FiraCode.zip")
	fontDest := filepath.Join(dir, ".termux", "font.ttf")
	createTestZip(t, zipPath, map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular-data",
		"FiraCodeNerdFont-Bold.ttf":    "bold-data",
	})

	var extracted []string
	cfg := platform.Config{Platform: platform.Termux, FontDest: fontDest}
	if err := InstallSelected(zipPath, "FiraCodeNerdFont-Bold.ttf", cfg, func(name string) {
		extracted = append(extracted, name)
	}); err != nil {
		t.Fatalf("InstallSelected failed: %v", err)
	}

	got, err := os.ReadFile(fontDest)
	if err != nil {
		t.Fatalf("read installed font: %v", err)
	}
	if string(got) != "bold-data" {
		t.Fatalf("expected bold-data, got %q", string(got))
	}
	if len(extracted) != 1 || extracted[0] != "FiraCodeNerdFont-Bold.ttf" {
		t.Fatalf("unexpected extraction callback: %+v", extracted)
	}
}

func TestInstallSelectedTermuxRejectsUnknownEntry(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "FiraCode.zip")
	createTestZip(t, zipPath, map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular-data",
	})

	err := InstallSelected(zipPath, "Missing.ttf", platform.Config{
		Platform: platform.Termux,
		FontDest: filepath.Join(dir, "font.ttf"),
	}, nil)
	if err == nil {
		t.Fatal("expected error for unknown entry")
	}
}

func TestInstallDesktopReportsEachExtractedFile(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "Hack.zip")
	destDir := filepath.Join(dir, "fonts")
	createTestZip(t, zipPath, map[string]string{
		"nested/Hack-Regular.ttf": "ttf-data",
		"nested/Hack-Bold.otf":    "otf-data",
		"LICENSE.txt":             "mit",
	})

	var extracted []string
	cfg := platform.Config{Platform: platform.MacOS, FontDest: destDir}
	if err := InstallSelected(zipPath, "", cfg, func(name string) {
		extracted = append(extracted, name)
	}); err != nil {
		t.Fatalf("InstallSelected failed: %v", err)
	}

	if len(extracted) != 2 {
		t.Fatalf("expected 2 extraction callbacks, got %+v", extracted)
	}
	for _, name := range []string{"Hack-Bold.otf", "Hack-Regular.ttf"} {
		found := false
		for _, got := range extracted {
			if got == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing callback for %s: %+v", name, extracted)
		}
	}
}

// Regression: a crafted backup manifest face name must not escape FontDest.
func TestApplyFaceRejectsTraversalName(t *testing.T) {
	cfg := platform.Config{Platform: platform.Linux, FontDest: filepath.Join(t.TempDir(), "fonts")}
	for _, name := range []string{"../../evil.ttf", "sub/evil.ttf", "/abs/evil.ttf"} {
		if err := ApplyFace(bytes.NewReader([]byte("font")), name, cfg); err == nil {
			t.Fatalf("ApplyFace(%q) accepted traversal name", name)
		}
	}
	if err := ApplyFace(bytes.NewReader([]byte("font")), "Good.ttf", cfg); err != nil {
		t.Fatalf("ApplyFace(valid) rejected: %v", err)
	}
}
