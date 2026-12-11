package installer

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// fontSig is a font file signature used for byte-for-byte matching.
type fontSig struct {
	size int64
	hash string
}

// ActiveFontMatchesZip reports whether any .ttf/.otf inside zipPath is
// byte-for-byte identical to one of activeFontPaths. This lets the UI mark a
// cached archive as "active" without storing extra state: it compares the real
// installed font with the real bytes inside the archive.
//
// Memory-safe: both files are streamed through a SHA-256 hash, never fully
// loaded into RAM. Cheap size checks run before any hashing. Returns false on
// any read error, missing font, or empty file.
func ActiveFontMatchesZip(zipPath string, activeFontPaths ...string) bool {
	sigs := activeSignatures(activeFontPaths)
	if len(sigs) == 0 {
		return false
	}
	return zipMatchesAny(zipPath, sigs)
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
// Termux only; returns empty otherwise.
//
// The active font is read and hashed ONCE; size checks filter candidates before
// any per-zip hashing, so this stays fast even with many cached archives. The
// caller can run it in a background command to keep the UI responsive.
func ActiveCachedZips(cfg platform.Config, cacheDir string, cachedZipNames []string) map[string]bool {
	active := make(map[string]bool)
	if cfg.Platform != platform.Termux {
		return active
	}
	paths := ActiveFontPaths(cfg)
	if len(paths) == 0 {
		return active
	}
	sigs := activeSignatures(paths) // read + hash the active font(s) once
	if len(sigs) == 0 {
		return active
	}
	for _, name := range cachedZipNames {
		if name == "" {
			continue
		}
		if zipMatchesAny(filepath.Join(cacheDir, name), sigs) {
			active[name] = true
		}
	}
	return active
}

// FindActiveFont returns the cached archive name, the inner face entry and the
// face's SHA-256 that are byte-identical to the currently applied Termux font.
// Termux only; ok is false when nothing in the cache matches.
func FindActiveFont(cfg platform.Config, cacheDir string, cachedZipNames []string) (archive, face, hash string, ok bool) {
	if cfg.Platform != platform.Termux {
		return "", "", "", false
	}
	sigs := activeSignatures(ActiveFontPaths(cfg))
	if len(sigs) == 0 {
		return "", "", "", false
	}
	for _, name := range cachedZipNames {
		if name == "" {
			continue
		}
		if entry, sum, matched := zipMatchingEntry(filepath.Join(cacheDir, name), sigs); matched {
			return name, entry, sum, true
		}
	}
	return "", "", "", false
}

// EntryHash returns the SHA-256 of a font entry inside zipPath. entry may be the
// full zip path or the base file name.
func EntryHash(zipPath, entry string) (string, bool) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", false
	}
	defer zr.Close()
	for _, f := range fontEntries(zr.File) {
		if f.Name == entry || path.Base(f.Name) == entry {
			return hashZipEntryStream(f)
		}
	}
	return "", false
}

// activeSignatures reads each path once and returns non-empty signatures.
func activeSignatures(paths []string) []fontSig {
	sigs := make([]fontSig, 0, len(paths))
	seen := make(map[string]bool)
	for _, p := range paths {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		sig, ok := signatureOfFile(p)
		if !ok {
			continue
		}
		sigs = append(sigs, sig)
	}
	return sigs
}

// zipMatchesAny returns true if any font inside the zip matches a signature.
func zipMatchesAny(zipPath string, sigs []fontSig) bool {
	_, _, ok := zipMatchingEntry(zipPath, sigs)
	return ok
}

// zipMatchingEntry returns the first font entry inside the zip matching a
// signature, together with its hash. Entries whose uncompressed size matches no
// signature are skipped WITHOUT hashing; only size-equal candidates are streamed.
func zipMatchingEntry(zipPath string, sigs []fontSig) (entry, hash string, ok bool) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", "", false
	}
	defer zr.Close()

	wantSizes := make(map[int64]bool, len(sigs))
	wantHash := make(map[string]bool, len(sigs))
	for _, s := range sigs {
		wantSizes[s.size] = true
		wantHash[s.hash] = true
	}

	for _, f := range fontEntries(zr.File) {
		if !wantSizes[int64(f.UncompressedSize64)] {
			continue // size differs -> cannot be byte-identical; skip hashing
		}
		sum, ok := hashZipEntryStream(f)
		if !ok || sum == emptySHA256 {
			continue
		}
		if wantHash[sum] {
			return f.Name, sum, true
		}
	}
	return "", "", false
}

func signatureOfFile(path string) (fontSig, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return fontSig{}, false
	}
	sum, ok := hashFileStream(path)
	if !ok || sum == emptySHA256 {
		return fontSig{}, false
	}
	return fontSig{size: info.Size(), hash: sum}, true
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
