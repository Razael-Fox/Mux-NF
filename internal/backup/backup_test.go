package backup

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func mustMarshalManifest(t *testing.T, m Manifest) string {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeZip(t *testing.T, zipPath string, files map[string]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(zipPath), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestScanCacheListsFaces(t *testing.T) {
	cache := t.TempDir()
	writeZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular",
		"FiraCodeNerdFont-Bold.ttf":    "bold",
		"README.md":                    "ignored",
	})
	writeZip(t, filepath.Join(cache, "Hack.zip"), map[string]string{
		"HackNerdFont-Regular.ttf": "hack",
	})

	faces, err := ScanCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	if len(faces) != 3 {
		t.Fatalf("expected 3 faces, got %d: %+v", len(faces), faces)
	}
	// Sorted by name: FiraCodeNerdFont-Bold, FiraCodeNerdFont-Regular, Hack...
	if faces[0].Name != "FiraCodeNerdFont-Bold.ttf" || faces[0].Archive != "FiraCode.zip" {
		t.Fatalf("unexpected first face: %+v", faces[0])
	}
}

func TestExportManifestAndImportRoundTrip(t *testing.T) {
	cache := t.TempDir()
	writeZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular-bytes",
		"FiraCodeNerdFont-Bold.ttf":    "bold-bytes",
	})
	faces, err := ScanCache(cache)
	if err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "out")
	zipPath, err := Export(cache, dest, faces, "FiraCodeNerdFont-Regular.ttf", "2.3.2", "termux")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(zipPath), "mux-nf-backup-") {
		t.Fatalf("unexpected artifact name: %s", zipPath)
	}

	m, err := ReadManifest(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != ManifestVersion || m.Platform != "termux" || m.ActiveFace != "FiraCodeNerdFont-Regular.ttf" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if len(m.Faces) != 2 || m.Faces[0].SHA256 == "" || m.Faces[0].Size == 0 || m.Faces[0].Path == "" {
		t.Fatalf("unexpected manifest faces: %+v", m.Faces)
	}

	fontDest := filepath.Join(t.TempDir(), ".termux", "font.ttf")
	cfg := platform.Config{Platform: platform.Termux, FontDest: fontDest}
	res, err := Import(zipPath, nil, cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Applied) != 2 || res.ActiveApplied != "FiraCodeNerdFont-Regular.ttf" {
		t.Fatalf("unexpected import result: %+v", res)
	}
	// The active face was applied last, so it is the installed font.
	got, err := os.ReadFile(fontDest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "regular-bytes" {
		t.Fatalf("expected active face installed last, got %q", got)
	}
}

func TestImportSelectedSubsetAndVerifyMismatch(t *testing.T) {
	cache := t.TempDir()
	writeZip(t, filepath.Join(cache, "Hack.zip"), map[string]string{"HackNerdFont-Regular.ttf": "hack"})
	faces, _ := ScanCache(cache)
	zipPath, err := Export(cache, t.TempDir(), faces, "", "2.3.2", "termux")
	if err != nil {
		t.Fatal(err)
	}

	cfg := platform.Config{Platform: platform.Termux, FontDest: filepath.Join(t.TempDir(), "font.ttf")}
	res, err := Import(zipPath, []string{"HackNerdFont-Regular.ttf"}, cfg, false)
	if err != nil || len(res.Applied) != 1 {
		t.Fatalf("subset import failed: %+v %v", res, err)
	}

	// Corrupt the stored face, then verify:true must refuse it.
	m, _ := ReadManifest(zipPath)
	writeZip(t, zipPath, map[string]string{
		"manifest.json": mustMarshalManifest(t, *m),
		m.Faces[0].Path: "corrupted",
	})
	if _, err := Import(zipPath, nil, cfg, true); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
}

func TestExportNeverOverwrites(t *testing.T) {
	cache := t.TempDir()
	writeZip(t, filepath.Join(cache, "Hack.zip"), map[string]string{"HackNerdFont-Regular.ttf": "hack"})
	faces, _ := ScanCache(cache)
	out := t.TempDir()
	first, err := Export(cache, out, faces, "", "2.3.2", "termux")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Export(cache, out, faces, "", "2.3.2", "termux")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("second export overwrote the first: %s", first)
	}
	for _, p := range []string{first, second} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing export %s: %v", p, err)
		}
	}
}

func TestReadManifestRejectsNonBackup(t *testing.T) {
	zipPath := filepath.Join(t.TempDir(), "other.zip")
	writeZip(t, zipPath, map[string]string{"font.ttf": "x"})
	if _, err := ReadManifest(zipPath); err == nil {
		t.Fatal("expected an error for a non-backup zip")
	}
}
