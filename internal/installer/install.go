package installer

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// Install streams font files (.ttf, .otf) directly from zipPath into the platform destination.
// It avoids loading the entire archive into RAM and avoids extracting unrelated files.
func Install(zipPath string, cfg platform.Config) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}
	defer zr.Close()

	fontFiles := make([]*zip.File, 0)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(f.Name))
		if ext == ".ttf" || ext == ".otf" {
			fontFiles = append(fontFiles, f)
		}
	}

	if len(fontFiles) == 0 {
		return errors.New("no .ttf or .otf font files found in archive")
	}

	switch cfg.Platform {
	case platform.Termux:
		candidate := pickTermuxCandidate(fontFiles)
		if candidate == nil {
			return errors.New("no compatible font file found for Termux")
		}
		if err := os.MkdirAll(filepath.Dir(cfg.FontDest), 0o755); err != nil {
			return err
		}
		if err := extractZipEntry(candidate, cfg.FontDest); err != nil {
			return err
		}
		_ = exec.Command("termux-reload-settings").Run()
		return nil

	case platform.MacOS, platform.Linux:
		if err := os.MkdirAll(cfg.FontDest, 0o755); err != nil {
			return err
		}
		for _, f := range fontFiles {
			base := filepath.Base(f.Name)
			if base == "" || base == "." || base == ".." {
				continue
			}
			target := filepath.Join(cfg.FontDest, base)
			if err := extractZipEntry(f, target); err != nil {
				return err
			}
		}
		if cfg.Platform == platform.Linux {
			_ = exec.Command("fc-cache", "-f").Run()
		}
		return nil

	default:
		return fmt.Errorf("unsupported platform: %s", cfg.Platform)
	}
}

func pickTermuxCandidate(files []*zip.File) *zip.File {
	for _, f := range files {
		base := strings.ToLower(filepath.Base(f.Name))
		if strings.Contains(base, "regular") && strings.HasSuffix(base, ".ttf") {
			return f
		}
	}
	for _, f := range files {
		base := strings.ToLower(filepath.Base(f.Name))
		if strings.Contains(base, "regular") {
			return f
		}
	}
	for _, f := range files {
		if strings.HasSuffix(strings.ToLower(f.Name), ".ttf") {
			return f
		}
	}
	for _, f := range files {
		if strings.HasSuffix(strings.ToLower(f.Name), ".otf") {
			return f
		}
	}
	return nil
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
