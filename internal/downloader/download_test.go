package downloader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestDownloadSuccessAndProgress(t *testing.T) {
	payload := strings.Repeat("nerd-font-binary-chunk-", 1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", itoa(len(payload)))
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "FiraCode.zip")
	var lastRatio float64
	if err := Download(context.Background(), srv.URL, dest, func(_, _ int64, ratio float64) {
		lastRatio = ratio
	}); err != nil {
		t.Fatalf("Download failed: %v", err)
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if string(got) != payload {
		t.Fatalf("downloaded payload mismatch")
	}
	if lastRatio != 1.0 {
		t.Fatalf("expected final progress 1.0, got %v", lastRatio)
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Fatalf("temporary .part file should be cleaned up")
	}
}

func TestDownloadHTTPErrorLeavesNoFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "Missing.zip")
	if err := Download(context.Background(), srv.URL, dest, nil); err == nil {
		t.Fatal("expected error on 404 response")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("destination file should not exist after error")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestDownloadResumesWithRange(t *testing.T) {
	payload := strings.Repeat("font-archive-data-", 128)
	prefix := payload[:20]
	var gotRange string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRange = r.Header.Get("Range")
		if gotRange != "bytes=20-" {
			t.Errorf("Range = %q, want bytes=20-", gotRange)
		}
		w.Header().Set("Content-Range", "bytes 20-"+itoa(len(payload)-1)+"/"+itoa(len(payload)))
		w.Header().Set("Content-Length", itoa(len(payload)-20))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte(payload[20:]))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "FiraCode.zip")
	if err := os.WriteFile(dest+".part", []byte(prefix), 0o644); err != nil {
		t.Fatal(err)
	}
	var progress []int64
	err := Download(context.Background(), srv.URL, dest, func(downloaded, total int64, ratio float64) {
		progress = append(progress, downloaded)
		if ratio > 1 {
			t.Errorf("ratio = %v > 1", ratio)
		}
	})
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != payload {
		t.Fatalf("resumed payload mismatch (err=%v)", err)
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Fatalf(".part should be removed after successful rename")
	}
	if len(progress) == 0 || progress[0] < 20 || progress[len(progress)-1] != int64(len(payload)) {
		t.Fatalf("unexpected cumulative progress: %v", progress)
	}
}

func TestDownloadRestartsWhenServerIgnoresRange(t *testing.T) {
	payload := "complete-zip-payload"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "Hack.zip")
	if err := os.WriteFile(dest+".part", []byte("stale-partial-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), srv.URL, dest, nil); err != nil {
		t.Fatalf("Download: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != payload {
		t.Fatalf("got %q (err=%v), want %q", got, err, payload)
	}
}

func TestDownloadRestartsOnBadContentRange(t *testing.T) {
	payload := "complete-zip-payload"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			// Claim a different start offset than requested.
			w.Header().Set("Content-Range", "bytes 0-"+itoa(len(payload)-1)+"/"+itoa(len(payload)))
			w.Header().Set("Content-Length", itoa(len(payload)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte(payload))
			return
		}
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "Hack.zip")
	if err := os.WriteFile(dest+".part", []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), srv.URL, dest, nil); err != nil {
		t.Fatalf("Download: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != payload {
		t.Fatalf("got %q (err=%v), want %q", got, err, payload)
	}
}

func TestDownloadKeepsPartOnInterruptionAndResumes(t *testing.T) {
	payload := strings.Repeat("interrupted-download-", 64)
	firstBytes := make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		if rng := r.Header.Get("Range"); rng != "" {
			start, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-"), 10, 64)
			if err != nil || start < 0 || start > int64(len(payload)) {
				t.Errorf("invalid Range %q", rng)
			}
			w.Header().Set("Content-Range", "bytes "+itoa(int(start))+"-"+itoa(len(payload)-1)+"/"+itoa(len(payload)))
			w.Header().Set("Content-Length", itoa(len(payload)-int(start)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte(payload[start:]))
			return
		}
		w.Header().Set("Content-Length", itoa(len(payload)))
		_, _ = w.Write([]byte(payload[:20]))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "Meslo.zip")
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- Download(ctx, srv.URL, dest, func(downloaded, _ int64, _ float64) {
			if downloaded > 0 {
				once.Do(func() { close(firstBytes) })
			}
		})
	}()
	<-firstBytes
	cancel()
	if err := <-errCh; err == nil {
		t.Fatal("expected error on cancelled download")
	}
	part, err := os.ReadFile(dest + ".part")
	if err != nil || len(part) < 20 {
		t.Fatalf(".part should be kept for resume (len=%d, err=%v)", len(part), err)
	}
	if err := Download(context.Background(), srv.URL, dest, nil); err != nil {
		t.Fatalf("resume after interruption: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != payload {
		t.Fatalf("resumed payload mismatch (err=%v)", err)
	}
}

func TestParseContentRange(t *testing.T) {
	cases := []struct {
		v         string
		wantStart int64
		wantTotal int64
		wantOK    bool
	}{
		{"bytes 20-99/100", 20, 100, true},
		{"bytes 20-99/*", 20, -1, true},
		{"bytes 0-0/1", 0, 1, true},
		{"bytes 20-99/20", 0, 0, false},
		{"bytes 50-40/100", 0, 0, false},
		{"items 20-99/100", 0, 0, false},
		{"", 0, 0, false},
	}
	for _, tc := range cases {
		s, total, ok := parseContentRange(tc.v)
		if ok != tc.wantOK || (ok && (s != tc.wantStart || total != tc.wantTotal)) {
			t.Errorf("parseContentRange(%q) = (%d, %d, %v), want (%d, %d, %v)",
				tc.v, s, total, ok, tc.wantStart, tc.wantTotal, tc.wantOK)
		}
	}
}

func TestDownloadHTTPErrorRemovesStalePart(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "Hack.zip")
	if err := os.WriteFile(dest+".part", []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), srv.URL, dest, nil); err == nil {
		t.Fatal("expected error on 404")
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Fatalf("stale .part should be removed on non-2xx response")
	}
}

func TestDownloadRestartsOn416(t *testing.T) {
	payload := "complete-zip-payload"
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n := atomic.AddInt32(&requests, 1); n == 1 {
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		if r.Header.Get("Range") != "" {
			t.Errorf("unexpected Range on clean retry: %q", r.Header.Get("Range"))
		}
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "Hack.zip")
	if err := os.WriteFile(dest+".part", []byte("longer-than-remote-file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), srv.URL, dest, nil); err != nil {
		t.Fatalf("Download: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != payload {
		t.Fatalf("got %q (err=%v), want %q", got, err, payload)
	}
}
