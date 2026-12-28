package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ProgressFunc reports download progress. total may be -1 if Content-Length is unknown.
type ProgressFunc func(downloaded, total int64, ratio float64)

var downloadClient = &http.Client{
	Timeout: 0, // Streaming large font archives over slow networks should not be cut off by a short total timeout.
	Transport: &http.Transport{
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	},
}

// Download streams the archive from url to destPath through a .part file.
// If a .part file exists, it requests an HTTP Range continuation and validates
// Content-Range before appending; if the server ignores the Range or sends an
// invalid range, the download restarts cleanly from zero. On failure the .part
// file is kept so the next run can resume without wasting bandwidth.
func Download(ctx context.Context, url, destPath string, onProgress ProgressFunc) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	tmpPath := destPath + ".part"
	resumeFrom := int64(0)
	if info, err := os.Stat(tmpPath); err == nil && info.Mode().IsRegular() {
		resumeFrom = info.Size()
	}

	resp, err := openDownload(ctx, url, resumeFrom)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// A 416 means the existing .part is unusable (e.g. larger than the remote
	// file); discard it and restart cleanly instead of failing forever.
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && resumeFrom > 0 {
		resp.Body.Close()
		if err := os.Remove(tmpPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		return Download(ctx, url, destPath, onProgress)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// A non-success response produced no valid bytes: discard any stale .part
		// so a later attempt does not try to resume from unrelated data.
		if err := os.Remove(tmpPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		return fmt.Errorf("download failed: %s (%d)", resp.Status, resp.StatusCode)
	}

	// Only append when the server answered 206 Partial Content and Content-Range
	// confirms it starts exactly where our .part ends.
	start := int64(0)
	if resumeFrom > 0 && resp.StatusCode == http.StatusPartialContent {
		gotStart, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
		if ok && gotStart == resumeFrom &&
			(total < 0 || resp.ContentLength < 0 || resp.ContentLength == total-resumeFrom) {
			start = resumeFrom
		}
	}
	if start == 0 {
		resumeFrom = 0
	}

	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if start > 0 {
		flags = os.O_CREATE | os.O_WRONLY
	}
	out, err := os.OpenFile(tmpPath, flags, 0o644)
	if err != nil {
		return err
	}
	// If the .part changed size between stat and open, restart from scratch.
	if start > 0 {
		info, statErr := out.Stat()
		if statErr != nil || info.Size() != start {
			if err := out.Truncate(0); err != nil {
				_ = out.Close()
				return err
			}
			start = 0
			resumeFrom = 0
		} else if _, seekErr := out.Seek(0, io.SeekEnd); seekErr != nil {
			_ = out.Close()
			return seekErr
		}
	}

	total := resp.ContentLength
	if total >= 0 {
		total += start
	}

	buf := make([]byte, 32*1024)
	downloaded := start
	lastReport := time.Time{}

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				_ = out.Close()
				return writeErr
			}
			downloaded += int64(n)
			if onProgress != nil && (time.Since(lastReport) >= 50*time.Millisecond || readErr == io.EOF) {
				ratio := 0.0
				if total > 0 {
					ratio = float64(downloaded) / float64(total)
					if ratio > 1 {
						ratio = 1
					}
				}
				onProgress(downloaded, total, ratio)
				lastReport = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = out.Close()
			return readErr
		}
	}

	if onProgress != nil && total > 0 {
		onProgress(total, total, 1.0)
	}

	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		return err
	}
	return nil
}

// openDownload sends a Range request when resumeFrom > 0.
func openDownload(ctx context.Context, url string, resumeFrom int64) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mux-nf/2.0.0")
	if resumeFrom > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", resumeFrom))
	}
	return downloadClient.Do(req)
}

// parseContentRange parses a "bytes start-end/total" header (total may be "*").
func parseContentRange(v string) (start, total int64, ok bool) {
	if !strings.HasPrefix(v, "bytes ") {
		return 0, 0, false
	}
	spec := strings.TrimPrefix(v, "bytes ")
	dash := strings.IndexByte(spec, '-')
	slash := strings.IndexByte(spec, '/')
	if dash <= 0 || slash <= dash+1 {
		return 0, 0, false
	}
	s, err1 := strconv.ParseInt(spec[:dash], 10, 64)
	e, err2 := strconv.ParseInt(spec[dash+1:slash], 10, 64)
	if err1 != nil || err2 != nil || e < s {
		return 0, 0, false
	}
	total = -1
	if spec[slash+1:] != "*" {
		t, err3 := strconv.ParseInt(spec[slash+1:], 10, 64)
		if err3 != nil || e >= t {
			return 0, 0, false
		}
		total = t
	}
	return s, total, true
}
