package installflow

import (
	"context"
	"os"
	"path/filepath"

	"github.com/Razael-Fox/Mux-NF/internal/downloader"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// EnsureCached checks whether the font archive is already cached locally.
// If it is, returns (true, nil) immediately with no preflight or download.
// If it is not cached, runs disk space and memory pressure preflight checks,
// then downloads the archive. Cancellation errors are passed through unchanged
// and never wrapped as *Failure.
func EnsureCached(ctx context.Context, cfg platform.Config, font github.FontAsset, onProgress downloader.ProgressFunc) (cached bool, err error) {
	zipPath := filepath.Join(cfg.CacheDir, font.Name)

	// Stat first to check if already cached.
	_, statErr := os.Stat(zipPath)
	if statErr == nil {
		// Cache hit — return immediately, no preflight, no download.
		return true, nil
	}

	// Stat error other than os.IsNotExist: classify and return.
	if !os.IsNotExist(statErr) {
		return false, ClassifyFailure(statErr)
	}

	// Miss: if context is cancelled, pass through unchanged (never *Failure).
	if ctx.Err() != nil {
		return false, ctx.Err()
	}

	// Disk space preflight check (existing overridable probe from preflight.go).
	if df := DiskSpaceFailure(cfg.CacheDir, font.Size); df != nil {
		return false, df
	}

	// Memory pressure preflight check (existing overridable probe from preflight.go).
	if mf := MemoryPressureFailure(); mf != nil {
		return false, mf
	}

	// Download the archive.
	err = downloader.Download(ctx, font.DownloadURL, zipPath, onProgress)
	if err != nil {
		// Cancellation must remain unchanged — never wrap as *Failure (pinned invariant).
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return false, ClassifyFailure(err)
	}

	// Success.
	return false, nil
}

// CheckExtractMemory re-checks memory pressure right before extraction.
// Returns ctx.Err() if the context is cancelled, or a MemoryFailure if
// available memory is too low, or nil if OK.
func CheckExtractMemory(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if f := MemoryPressureFailure(); f != nil {
		return f
	}
	return nil
}

// InstallCached wraps installer.InstallSelected, classifying any error
// via ClassifyFailure while preserving nil return for nil input.
func InstallCached(zipPath, entry string, cfg platform.Config, onFont func(string)) error {
	err := installer.InstallSelected(zipPath, entry, cfg, onFont)
	if err == nil {
		return nil
	}
	return ClassifyFailure(err)
}
