// Package backup exports cached font faces to a portable zip outside app
// storage and imports them back. It is Termux-oriented: the cache and profile
// live in app storage, which clearing app data destroys, so the artifact is the
// only copy that survives.
package backup

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// ManifestVersion is the format version written by this build. Readers must
// ignore unknown fields so a newer manifest still loads.
const ManifestVersion = 1

// Face is one font file inside a cached archive.
type Face struct {
	Archive string `json:"archive"` // cached zip base name
	Entry   string `json:"entry"`   // full path inside the archive
	Name    string `json:"name"`    // base file name
	Size    uint64 `json:"size"`
}

// ManifestFace records one exported face.
type ManifestFace struct {
	Archive string `json:"archive"`
	Face    string `json:"face"`
	Path    string `json:"path"`
	Size    uint64 `json:"size"`
	SHA256  string `json:"sha256"`
}

// Manifest describes a backup artifact.
type Manifest struct {
	Version    int            `json:"version"`
	Created    string         `json:"created"`
	MuxNF      string         `json:"muxNF"`
	Platform   string         `json:"platform"`
	ActiveFace string         `json:"activeFace,omitempty"`
	Faces      []ManifestFace `json:"faces"`
}

// ImportResult reports what an import applied.
type ImportResult struct {
	Applied       []string
	ActiveApplied string
}

// ScanCache lists every .ttf/.otf face in the cached archives, sorted by name.
// Only zip central directories are read; nothing is decompressed.
func ScanCache(cacheDir string) ([]Face, error) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var faces []Face
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".zip") {
			continue
		}
		files, err := installer.ListFontFiles(filepath.Join(cacheDir, entry.Name()))
		if err != nil {
			continue // unreadable archive: skip it, the UI notes nothing it cannot show
		}
		for _, f := range files {
			faces = append(faces, Face{Archive: entry.Name(), Entry: f.Entry, Name: f.Name, Size: f.Size})
		}
	}
	sort.Slice(faces, func(i, j int) bool {
		ai, aj := strings.ToLower(faces[i].Name), strings.ToLower(faces[j].Name)
		if ai == aj {
			return faces[i].Archive < faces[j].Archive
		}
		return ai < aj
	})
	return faces, nil
}

// Export copies the selected faces from the cache into a new backup zip in
// destDir. The cache is never modified. It returns the artifact path.
func Export(cacheDir, destDir string, selected []Face, activeFace, version, platformName string) (string, error) {
	if len(selected) == 0 {
		return "", errors.New("select at least one face to back up")
	}
	if destDir == "" {
		return "", errors.New("choose a destination folder")
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}

	// Never overwrite an earlier backup: two exports in the same minute get a
	// numeric suffix.
	base := fmt.Sprintf("mux-nf-backup-%s", time.Now().Format("20060102-1504"))
	final := filepath.Join(destDir, base+".zip")
	for i := 2; ; i++ {
		if _, err := os.Stat(final); os.IsNotExist(err) {
			break
		}
		final = filepath.Join(destDir, fmt.Sprintf("%s-%d.zip", base, i))
	}
	tmp := final + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	cleanup := true
	defer func() {
		out.Close()
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()

	zw := zip.NewWriter(out)
	manifest := Manifest{
		Version:    ManifestVersion,
		Created:    time.Now().Format(time.RFC3339),
		MuxNF:      version,
		Platform:   platformName,
		ActiveFace: activeFace,
	}
	used := make(map[string]bool)
	for _, face := range selected {
		src := filepath.Join(cacheDir, face.Archive)
		zr, err := zip.OpenReader(src)
		if err != nil {
			return "", fmt.Errorf("open %s: %w", face.Archive, err)
		}
		zf := findEntry(zr.File, face.Entry, face.Name)
		if zf == nil {
			zr.Close()
			return "", fmt.Errorf("%s not found in %s", face.Name, face.Archive)
		}
		stored := storedPath(face, used)
		rc, err := zf.Open()
		if err != nil {
			zr.Close()
			return "", err
		}
		w, err := zw.Create("faces/" + stored)
		if err != nil {
			rc.Close()
			zr.Close()
			return "", err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(w, h), rc)
		rc.Close()
		zr.Close()
		if err != nil {
			return "", err
		}
		manifest.Faces = append(manifest.Faces, ManifestFace{
			Archive: face.Archive,
			Face:    face.Name,
			Path:    "faces/" + stored,
			Size:    uint64(n),
			SHA256:  hex.EncodeToString(h.Sum(nil)),
		})
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", err
	}
	mw, err := zw.Create("manifest.json")
	if err != nil {
		return "", err
	}
	if _, err := mw.Write(data); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, final); err != nil {
		return "", err
	}
	cleanup = false
	return final, nil
}

// ReadManifest loads and validates the manifest of a backup zip.
func ReadManifest(zipPath string) (*Manifest, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open backup: %w", err)
	}
	defer zr.Close()
	return manifestFrom(zr.File)
}

func manifestFrom(files []*zip.File) (*Manifest, error) {
	for _, f := range files {
		if f.Name != "manifest.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		var m Manifest
		if err := json.NewDecoder(io.LimitReader(rc, 1<<20)).Decode(&m); err != nil {
			return nil, fmt.Errorf("read manifest: %w", err)
		}
		if m.Version < 1 || len(m.Faces) == 0 {
			return nil, errors.New("this backup contains no font files")
		}
		return &m, nil
	}
	return nil, errors.New("this file is not a Mux-NF backup")
}

// Import applies the selected faces (by base name; empty means all) from a
// backup zip through the normal installer path. The manifest's active face is
// applied last when it is among the selection. verify enables SHA-256 checks.
func Import(zipPath string, selected []string, cfg platform.Config, verify bool) (ImportResult, error) {
	var result ImportResult
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return result, fmt.Errorf("open backup: %w", err)
	}
	defer zr.Close()
	m, err := manifestFrom(zr.File)
	if err != nil {
		return result, err
	}

	want := make(map[string]bool, len(selected))
	for _, name := range selected {
		want[name] = true
	}
	var ordered []ManifestFace
	for _, f := range m.Faces {
		if len(want) == 0 || want[f.Face] {
			ordered = append(ordered, f)
		}
	}
	// Apply the active face last so it survives the single-font Termux install.
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Face != m.ActiveFace && ordered[j].Face == m.ActiveFace
	})
	if len(ordered) == 0 {
		return result, errors.New("no selected faces are in this backup")
	}

	for _, face := range ordered {
		zf := findEntry(zr.File, face.Path, path.Base(face.Path))
		if zf == nil {
			return result, fmt.Errorf("%s missing from backup", face.Face)
		}
		if err := applyFace(zf, face, cfg, verify); err != nil {
			return result, err
		}
		result.Applied = append(result.Applied, face.Face)
		if face.Face == m.ActiveFace {
			result.ActiveApplied = face.Face
		}
	}
	return result, nil
}

func applyFace(zf *zip.File, face ManifestFace, cfg platform.Config, verify bool) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	if !verify {
		return installer.ApplyFace(rc, face.Face, cfg)
	}
	// Verify on disk (streamed, memory-safe) before touching the installed font.
	tmp, err := os.CreateTemp("", "mux-nf-face-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), rc); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != face.SHA256 {
		return fmt.Errorf("checksum mismatch for %s", face.Face)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	return installer.ApplyFace(tmp, face.Face, cfg)
}

func findEntry(files []*zip.File, full, base string) *zip.File {
	for _, f := range files {
		if f.Name == full {
			return f
		}
	}
	if base == "" {
		return nil
	}
	for _, f := range files {
		if path.Base(f.Name) == base {
			return f
		}
	}
	return nil
}

// storedPath keeps face file names unique inside faces/.
func storedPath(face Face, used map[string]bool) string {
	name := face.Name
	if used[name] {
		ext := path.Ext(name)
		name = strings.TrimSuffix(name, ext) + "-" + strings.TrimSuffix(face.Archive, path.Ext(face.Archive)) + ext
	}
	for i := 2; used[name]; i++ {
		ext := path.Ext(face.Name)
		name = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(face.Name, ext), i, ext)
	}
	used[name] = true
	return name
}
