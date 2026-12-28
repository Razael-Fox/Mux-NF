package installflow

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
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

func TestEnsureCachedCorruptRedownloads(t *testing.T) {
	useProbes(t, 1<<62, 1<<62)
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "Hack.zip")
	// Corrupt/truncated cache: not a valid zip.
	if err := os.WriteFile(zipPath, []byte("not-a-zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		zw := zip.NewWriter(w)
		f, _ := zw.Create("HackNerdFont-Regular.ttf")
		_, _ = f.Write([]byte("ok"))
		_ = zw.Close()
	}))
	defer srv.Close()

	cfg := platform.Config{CacheDir: dir}
	font := github.FontAsset{Name: "Hack.zip", DownloadURL: srv.URL, Size: 10}
	cached, err := EnsureCached(context.Background(), cfg, font, nil)
	if err != nil {
		t.Fatalf("EnsureCached: %v", err)
	}
	if cached {
		t.Fatal("corrupt cache must not be treated as a hit")
	}
	if err := validateCachedArchive(zipPath); err != nil {
		t.Fatalf("re-downloaded cache is not a valid zip: %v", err)
	}
}

func TestEnsureCachedHitSkipsPreflightAndDownload(t *testing.T) {
	calls := useProbes(t, 0, 0) // would fail both preflights if consulted
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "Hack.zip")
	// A valid zip is required now that cache hits are validated.
	writeZip(t, zipPath, map[string]string{"HackNerdFont-Regular.ttf": "ok"})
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

// TestEnsureCachedResumesInterruptedDownload verifies that a cancelled download
// keeps its .part file and that a subsequent attempt continues via HTTP Range
// instead of starting over, producing a valid cached archive.
func TestEnsureCachedResumesInterruptedDownload(t *testing.T) {
	useProbes(t, 1<<62, 1<<62)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("HackNerdFont-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(strings.Repeat("font-data-", 256))); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	payload := buf.Bytes()
	prefixLen := 32
	var attempts atomic.Int32
	firstBytes := make(chan struct{})
	var once sync.Once

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := attempts.Add(1)
		w.Header().Set("Accept-Ranges", "bytes")
		if rng := r.Header.Get("Range"); rng != "" {
			start, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-"))
			if err != nil || start != prefixLen {
				t.Errorf("attempt %d: unexpected Range %q", attempt, rng)
				http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(payload)-1, len(payload)))
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)-start))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[start:])
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload[:prefixLen])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfg := platform.Config{CacheDir: dir}
	font := github.FontAsset{Name: "Hack.zip", DownloadURL: srv.URL, Size: int64(len(payload))}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-firstBytes
		cancel()
	}()
	_, err = EnsureCached(ctx, cfg, font, func(downloaded, _ int64, _ float64) {
		if downloaded >= int64(prefixLen) {
			once.Do(func() { close(firstBytes) })
		}
	})
	if err != context.Canceled {
		t.Fatalf("first attempt err = %v, want context.Canceled", err)
	}
	part, err := os.ReadFile(filepath.Join(dir, "Hack.zip.part"))
	if err != nil || len(part) != prefixLen {
		t.Fatalf(".part = %d bytes (err=%v), want %d", len(part), err, prefixLen)
	}

	cached, err := EnsureCached(context.Background(), cfg, font, nil)
	if err != nil || cached {
		t.Fatalf("resume attempt = (%v, %v), want (false, nil)", cached, err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("server attempts = %d, want 2", attempts.Load())
	}
	if err := validateCachedArchive(filepath.Join(dir, "Hack.zip")); err != nil {
		t.Fatalf("resumed cache is not a valid zip: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Hack.zip.part")); !os.IsNotExist(err) {
		t.Fatalf(".part should be cleaned up after successful resume")
	}
}
