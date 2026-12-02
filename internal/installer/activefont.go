package installer

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// ActiveFontMatchesZip reports whether any .ttf/.otf inside zipPath is
// byte-for-byte identical to one of activeFontPaths. This lets the UI mark a
// cached archive as "active" without storing extra state: it compares the real
// installed font with the real bytes inside the archive.
//
// Memory-safe: both files are streamed through a SHA-256 hash, never fully
// loaded into RAM. Returns false on any read error, missing font, or empty file.
func ActiveFontMatchesZip(zipPath string, activeFontPaths ...string) bool {
	want := make(map[string]bool, len(activeFontPaths))
	for _, p := range activeFontPaths {
		if p == "" {
			continue
		}
		sum, ok := hashFileStream(p)
		if !ok || sum == emptySHA256 {
			continue
		}
		want[sum] = true
	}
	if len(want) == 0 {
		return false
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return false
	}
	defer zr.Close()

	for _, f := range fontEntries(zr.File) {
		sum, ok := hashZipEntryStream(f)
		if !ok || sum == emptySHA256 {
			continue
		}
		if want[sum] {
			return true
		}
	}
	return false
}

// ActiveFontPaths returns the file(s) whose bytes represent the currently
// applied font. On Termux this is ~/.termux/font.ttf or ~/.termux/font.otf
// (Termux activates a single file; only one will exist). Only meaningful for
// Termux; other platforms install many fonts and have no single active font.
func ActiveFontPaths(cfg platform.Config) []string {
	if cfg.Platform != platform.Termux {
		return nil
	}
	if cfg.FontDest == "" {
		return nil
	}

	dir := filepath.Dir(cfg.FontDest)
	candidates := []string{cfg.FontDest}

	// Termux accepts either ~/.termux/font.ttf or ~/.termux/font.otf.
	ext := strings.ToLower(filepath.Ext(cfg.FontDest))
	switch ext {
	case ".ttf":
		candidates = append(candidates, filepath.Join(dir, "font.otf"))
	case ".otf":
		candidates = append(candidates, filepath.Join(dir, "font.ttf"))
	default:
		candidates = append(candidates, filepath.Join(dir, "font.ttf"), filepath.Join(dir, "font.otf"))
	}
	return candidates
}

// ActiveCachedZips returns the names (base .zip names) of cached archives in
// cacheDir that contain a font byte-identical to the currently applied font.
// Termux only; returns nil otherwise.
func ActiveCachedZips(cfg platform.Config, cacheDir string, cachedZipNames []string) map[string]bool {
	active := make(map[string]bool)
	if cfg.Platform != platform.Termux {
		return active
	}
	paths := ActiveFontPaths(cfg)
	if len(paths) == 0 {
		return active
	}
	for _, name := range cachedZipNames {
		if name == "" {
			continue
		}
		zipPath := filepath.Join(cacheDir, name)
		if ActiveFontMatchesZip(zipPath, paths...) {
			active[name] = true
		}
	}
	return active
}

// emptySHA256 is SHA-256 of empty input; never a real font.
const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func hashFileStream(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	return hashStream(f)
}

func hashZipEntryStream(zf *zip.File) (string, bool) {
	rc, err := zf.Open()
	if err != nil {
		return "", false
	}
	defer rc.Close()
	return hashStream(rc)
}

func hashStream(r io.Reader) (string, bool) {
	h := sha256.New()
	buf := make([]byte, 32*1024)
	if _, err := io.CopyBuffer(h, r, buf); err != nil {
		return "", false
	}
	return hex.EncodeToString(h.Sum(nil)), true
}
