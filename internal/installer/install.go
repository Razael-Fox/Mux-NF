package installer

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// FontFile describes a .ttf/.otf entry inside a font archive.
type FontFile struct {
	Entry string // full path inside the zip (used for extraction)
	Name  string // base file name (used for display)
	Size  uint64
}

// Install streams font files (.ttf, .otf) directly from zipPath into the platform destination.
// It avoids loading the entire archive into RAM and avoids extracting unrelated files.
func Install(zipPath string, cfg platform.Config) error {
	return InstallSelected(zipPath, "", cfg, nil)
}

// InstallSelected installs fonts from zipPath. On Termux a single file is applied
// as the active font: entry selects it by zip path or base name, and an empty
// entry falls back to the recommended face. Other platforms always install every
// font file. onFont, when non-nil, is called with the display name of each
// extracted file.
func InstallSelected(zipPath, entry string, cfg platform.Config, onFont func(string)) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}
	defer zr.Close()

	zipFiles := fontEntries(zr.File)
	if len(zipFiles) == 0 {
		return errors.New("no .ttf or .otf font files found in archive")
	}

	switch cfg.Platform {
	case platform.Termux:
		files := describeFonts(zipFiles)
		target := entry
		if target == "" {
			target = RecommendedEntry(files)
		}
		if target == "" {
			return errors.New("no compatible font file found for Termux")
		}

		chosen := findFontEntry(zipFiles, target)
		if chosen == nil {
			return fmt.Errorf("font file %q not found in archive", target)
		}
		if err := os.MkdirAll(filepath.Dir(cfg.FontDest), 0o755); err != nil {
			return err
		}
		if err := extractZipEntry(chosen, cfg.FontDest); err != nil {
			return err
		}
		notifyFont(onFont, path.Base(chosen.Name))
		if err := reloadFonts(cfg.Platform); err != nil {
			return err
		}
		return nil

	case platform.MacOS, platform.Linux:
		if err := os.MkdirAll(cfg.FontDest, 0o755); err != nil {
			return err
		}
		for _, f := range zipFiles {
			base := path.Base(f.Name)
			if base == "" || base == "." || base == ".." {
				continue
			}
			target := filepath.Join(cfg.FontDest, base)
			if err := extractZipEntry(f, target); err != nil {
				return err
			}
			notifyFont(onFont, base)
		}
		if err := reloadFonts(cfg.Platform); err != nil {
			return err
		}
		return nil

	default:
		return fmt.Errorf("unsupported platform: %s", cfg.Platform)
	}
}

// ListFontFiles returns the .ttf/.otf entries in zipPath, sorted by name.
func ListFontFiles(zipPath string) ([]FontFile, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	defer zr.Close()

	files := describeFonts(fontEntries(zr.File))
	sort.Slice(files, func(i, j int) bool {
		ai := strings.ToLower(files[i].Name)
		aj := strings.ToLower(files[j].Name)
		if ai == aj {
			return files[i].Entry < files[j].Entry
		}
		return ai < aj
	})
	return files, nil
}

// RecommendedEntry picks the best default face for the single-font Termux setup.
func RecommendedEntry(files []FontFile) string {
	for _, f := range files {
		base := strings.ToLower(f.Name)
		if strings.Contains(base, "regular") && strings.HasSuffix(base, ".ttf") {
			return f.Entry
		}
	}
	for _, f := range files {
		if strings.Contains(strings.ToLower(f.Name), "regular") {
			return f.Entry
		}
	}
	for _, f := range files {
		if strings.HasSuffix(strings.ToLower(f.Name), ".ttf") {
			return f.Entry
		}
	}
	for _, f := range files {
		if strings.HasSuffix(strings.ToLower(f.Name), ".otf") {
			return f.Entry
		}
	}
	return ""
}

// fontEntries filters an archive down to usable font files, skipping directories
// and macOS resource-fork metadata (__MACOSX/._Font.ttf).
func fontEntries(zipFiles []*zip.File) []*zip.File {
	found := make([]*zip.File, 0)
	seen := make(map[string]bool, len(zipFiles))
	for _, f := range zipFiles {
		if f.FileInfo().IsDir() {
			continue
		}
		name := f.Name
		if strings.HasPrefix(name, "__MACOSX/") || strings.Contains(name, "/__MACOSX/") {
			continue
		}
		base := path.Base(name)
		if strings.HasPrefix(base, "._") {
			continue
		}
		ext := strings.ToLower(path.Ext(name))
		if ext != ".ttf" && ext != ".otf" {
			continue
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		found = append(found, f)
	}
	return found
}

func describeFonts(zipFiles []*zip.File) []FontFile {
	files := make([]FontFile, 0, len(zipFiles))
	for _, f := range zipFiles {
		files = append(files, FontFile{
			Entry: f.Name,
			Name:  path.Base(f.Name),
			Size:  f.UncompressedSize64,
		})
	}
	return files
}

func findFontEntry(zipFiles []*zip.File, entry string) *zip.File {
	for _, f := range zipFiles {
		if f.Name == entry {
			return f
		}
	}
	for _, f := range zipFiles {
		if path.Base(f.Name) == entry {
			return f
		}
	}
	return nil
}

// ApplyFace streams one font file from r into the platform destination, as if it
// had been extracted from an archive. Used when importing a backup, where the
// font bytes live in a zip under faces/ rather than an upstream archive layout.
func ApplyFace(r io.Reader, baseName string, cfg platform.Config) error {
	if baseName == "" || baseName == "." || baseName == ".." || baseName != filepath.Base(baseName) {
		return errors.New("invalid font file name")
	}
	switch cfg.Platform {
	case platform.Termux, platform.MacOS, platform.Linux:
	default:
		return fmt.Errorf("unsupported platform: %s", cfg.Platform)
	}

	dest := cfg.FontDest
	if cfg.Platform != platform.Termux {
		if err := os.MkdirAll(cfg.FontDest, 0o755); err != nil {
			return err
		}
		dest = filepath.Join(cfg.FontDest, baseName)
	} else if err := os.MkdirAll(filepath.Dir(cfg.FontDest), 0o755); err != nil {
		return err
	}

	tmpDest := dest + ".tmp"
	out, err := os.OpenFile(tmpDest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		out.Close()
		if cleanup {
			_ = os.Remove(tmpDest)
		}
	}()

	buf := make([]byte, 32*1024)
	if _, err := io.CopyBuffer(out, r, buf); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpDest, dest); err != nil {
		return err
	}
	cleanup = false

	if err := reloadFonts(cfg.Platform); err != nil {
		return err
	}
	return nil
}

// reloadFonts triggers a platform font reload so the newly installed font is
// picked up. It returns a wrapped error when the reload command runs but fails,
// so the caller can surface a real failure instead of reporting success. A
// missing command is treated as non-fatal because the font files were already
// written successfully.
func reloadFonts(p platform.Kind) error {
	var cmd *exec.Cmd
	var label string
	switch p {
	case platform.Termux:
		cmd = exec.Command("termux-reload-settings")
		label = "reload termux settings (termux-reload-settings)"
	case platform.Linux:
		cmd = exec.Command("fc-cache", "-f")
		label = "refresh font cache (fc-cache -f)"
	default:
		return nil
	}
	if err := cmd.Run(); err != nil {
		// A missing reload tool must not fail an otherwise successful install.
		if errors.Is(err, exec.ErrNotFound) {
			return nil
		}
		if ee, ok := err.(*exec.Error); ok && errors.Is(ee.Err, exec.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("%s: %w", label, err)
	}
	return nil
}

func notifyFont(onFont func(string), name string) {
	if onFont != nil {
		onFont(name)
	}
}

func extractZipEntry(zf *zip.File, destPath string) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmpDest := destPath + ".tmp"
	out, err := os.OpenFile(tmpDest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	cleanup := true
	defer func() {
		out.Close()
		if cleanup {
			_ = os.Remove(tmpDest)
		}
	}()

	buf := make([]byte, 32*1024)
	if _, err := io.CopyBuffer(out, rc, buf); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpDest, destPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}
