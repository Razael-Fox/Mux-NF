package installflow

import (
	"archive/zip"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func useProbes(t *testing.T, diskFree uint64, memAvail uint64) *atomic.Int32 {
	t.Helper()
	origDisk, origMem := FreeDiskBytes, AvailableMemoryBytes
	t.Cleanup(func() { FreeDiskBytes, AvailableMemoryBytes = origDisk, origMem })
	calls := &atomic.Int32{}
	FreeDiskBytes = func(string) (uint64, error) { calls.Add(1); return diskFree, nil }
	AvailableMemoryBytes = func() (uint64, error) { calls.Add(1); return memAvail, nil }
	return calls
}

func writeZip(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureCachedHitSkipsPreflightAndDownload(t *testing.T) {
	calls := useProbes(t, 0, 0) // would fail both preflights if consulted
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Hack.zip"), []byte("zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()

	cfg := platform.Config{CacheDir: dir}
	font := github.FontAsset{Name: "Hack.zip", DownloadURL: srv.URL, Size: 1 << 30}
	cached, err := EnsureCached(context.Background(), cfg, font, nil)
	if err != nil || !cached {
		t.Fatalf("got (%v, %v), want (true, nil)", cached, err)
	}
	if calls.Load() != 0 {
		t.Fatalf("preflight probes called %d times on cache hit, want 0", calls.Load())
	}
	if hits.Load() != 0 {
		t.Fatalf("server hit %d times on cache hit, want 0", hits.Load())
	}
}

func TestEnsureCachedMissDownloads(t *testing.T) {
	useProbes(t, 1<<62, 1<<62)
	dir := t.TempDir()
	payload := []byte("fake-zip-bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := platform.Config{CacheDir: dir}
	font := github.FontAsset{Name: "Hack.zip", DownloadURL: srv.URL, Size: int64(len(payload))}
	var ratios []float64
	cached, err := EnsureCached(context.Background(), cfg, font, func(_, _ int64, ratio float64) {
		ratios = append(ratios, ratio)
	})
	if err != nil || cached {
		t.Fatalf("got (%v, %v), want (false, nil)", cached, err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "Hack.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("downloaded content = %q, want %q", got, payload)
	}
	if len(ratios) == 0 || ratios[len(ratios)-1] != 1.0 {
		t.Fatalf("progress ratios = %v, want final 1.0", ratios)
	}
}

func TestEnsureCachedPreflightBlocks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("server must not be contacted when preflight fails")
	}))
	defer srv.Close()
	cfg := platform.Config{CacheDir: t.TempDir()}
	font := github.FontAsset{Name: "Hack.zip", DownloadURL: srv.URL, Size: 64 << 20}

	useProbes(t, 1<<20, 1<<62) // disk full
	_, err := EnsureCached(context.Background(), cfg, font, nil)
	var f *Failure
	if !errors.As(err, &f) || f.Kind != KindDiskFull {
		t.Fatalf("disk preflight: got %v, want *Failure KindDiskFull", err)
	}

	useProbes(t, 1<<62, 1<<20) // low memory
	_, err = EnsureCached(context.Background(), cfg, font, nil)
	if !errors.As(err, &f) || f.Kind != KindMemory {
		t.Fatalf("memory preflight: got %v, want *Failure KindMemory", err)
	}
}

func TestEnsureCachedCancellationPassthrough(t *testing.T) {
	calls := useProbes(t, 1<<62, 1<<62)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := platform.Config{CacheDir: t.TempDir()}
	font := github.FontAsset{Name: "Hack.zip", DownloadURL: "http://127.0.0.1:0/nope", Size: 10}
	_, err := EnsureCached(ctx, cfg, font, nil)
	if err != context.Canceled {
		t.Fatalf("err = %v, want context.Canceled identity", err)
	}
	var f *Failure
	if errors.As(err, &f) {
		t.Fatal("cancellation must not be wrapped as *Failure")
	}
	if calls.Load() != 0 {
		t.Fatalf("preflight probes called %d times, want 0", calls.Load())
	}
}

func TestCheckExtractMemory(t *testing.T) {
	useProbes(t, 1<<62, 4<<20)
	err := CheckExtractMemory(context.Background())
	var f *Failure
	if !errors.As(err, &f) || f.Kind != KindMemory {
		t.Fatalf("low memory: got %v, want *Failure KindMemory", err)
	}

	useProbes(t, 1<<62, 1<<62)
	if err := CheckExtractMemory(context.Background()); err != nil {
		t.Fatalf("healthy: got %v, want nil", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := CheckExtractMemory(ctx); err != context.Canceled {
		t.Fatalf("cancelled: got %v, want context.Canceled", err)
	}
}

func TestInstallCached(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "FiraCode.zip")
	writeZip(t, zipPath, map[string]string{
		"FiraCodeNerdFont-Bold.ttf":    "bold-data",
		"FiraCodeNerdFont-Regular.ttf": "regular-data",
	})
	fontDest := filepath.Join(dir, ".termux", "font.ttf")
	cfg := platform.Config{Platform: platform.Termux, FontDest: fontDest, CacheDir: dir}

	var extracted []string
	if err := InstallCached(zipPath, "", cfg, func(name string) { extracted = append(extracted, name) }); err != nil {
		t.Fatalf("InstallCached: %v", err)
	}
	got, err := os.ReadFile(fontDest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "regular-data" {
		t.Fatalf("installed content = %q, want regular-data", got)
	}
	if len(extracted) != 1 {
		t.Fatalf("onFont called %d times, want 1", len(extracted))
	}
}

func TestInstallCachedMissingZip(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}
	err := InstallCached(filepath.Join(t.TempDir(), "nope.zip"), "", cfg, nil)
	var f *Failure
	if !errors.As(err, &f) {
		t.Fatalf("got %T %v, want *Failure", err, err)
	}
	if f.Kind != KindError {
		t.Fatalf("Kind = %v, want KindError", f.Kind)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("errors.Is(fs.ErrNotExist) = false for %v", err)
	}
}
