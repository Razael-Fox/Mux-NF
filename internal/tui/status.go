package tui

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/charmbracelet/lipgloss"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// statusKind selects the visual treatment and message for the progress status.
type statusKind int

const (
	statusInfo statusKind = iota
	statusDownloading
	statusOffline
	statusDiskFull
	statusMemory
	statusError
)

// animates reports whether this status gets the animated status text.
func (k statusKind) animates() bool {
	return k != statusInfo
}

const (
	// diskSafetyMargin is kept free on top of the archive size so extraction and
	// temporary files do not immediately fill the device.
	diskSafetyMargin = 32 << 20
	// minAvailableMemory aborts before processing when the OS reports less
	// memory than this, instead of risking an OOM kill with no explanation.
	minAvailableMemory = 32 << 20
)

// OS resource probes, overridable in tests.
var (
	freeDiskBytes        = platform.FreeDiskBytes
	availableMemoryBytes = platform.AvailableMemoryBytes
)

// classifyFailure maps a download/install error to a status state and a clear,
// user-facing explanation. The message always says what went wrong and, for
// offline/disk/memory cases, why.
func classifyFailure(err error) (statusKind, string) {
	switch {
	case err == nil:
		return statusInfo, ""
	case errors.Is(err, syscall.ENOSPC):
		return statusDiskFull, "Disk full — no space left; free up space and retry"
	case errors.Is(err, syscall.ENOMEM):
		return statusMemory, "Low memory — system out of RAM; close other apps and retry"
	case isConnectivityError(err):
		return statusOffline, "Offline — cannot reach GitHub; check your connection and retry"
	default:
		reason := strings.TrimSpace(err.Error())
		if reason == "" {
			reason = "unknown error"
		}
		return statusError, "Error — " + reason
	}
}

// isConnectivityError reports whether err looks like a network problem rather
// than a bug or a bad archive.
func isConnectivityError(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	for _, target := range []error{
		syscall.ECONNREFUSED,
		syscall.ECONNRESET,
		syscall.ENETUNREACH,
		syscall.EHOSTUNREACH,
		syscall.ETIMEDOUT,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// diskSpaceFailure returns a clear message when the download cache filesystem
// does not have room for the archive plus a safety margin.
func diskSpaceFailure(dir string, archiveSize int64) (string, bool) {
	if archiveSize <= 0 {
		return "", false
	}
	free, err := freeDiskBytes(dir)
	if err != nil {
		return "", false
	}
	required := uint64(archiveSize) + diskSafetyMargin
	if free >= required {
		return "", false
	}
	return fmt.Sprintf("Disk full — free up space and retry (need %s, only %s free)",
		humanBytes(required), humanBytes(free)), true
}

// memoryPressureFailure returns a clear message when the OS reports too little
// available RAM to continue safely.
func memoryPressureFailure() (string, bool) {
	available, err := availableMemoryBytes()
	if err != nil {
		return "", false
	}
	if available >= minAvailableMemory {
		return "", false
	}
	return fmt.Sprintf("Low memory — close other apps and retry (only %s RAM available)",
		humanBytes(available)), true
}

// humanBytes formats a byte count for the status line.
func humanBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// statusKindFromStatus infers a status kind from the message text for events
// that did not set one explicitly.
func statusKindFromStatus(status string) statusKind {
	switch {
	case isDownloadingStatus(status):
		return statusDownloading
	case strings.HasPrefix(status, "Offline"):
		return statusOffline
	case strings.HasPrefix(status, "Disk full"):
		return statusDiskFull
	case strings.HasPrefix(status, "Low memory"):
		return statusMemory
	case strings.HasPrefix(status, "Error"):
		return statusError
	default:
		return statusInfo
	}
}

// statusStyleForKind returns the static style used when not animating.
func statusStyleForKind(kind statusKind) lipgloss.Style {
	switch kind {
	case statusOffline:
		return StyleWarning
	case statusDiskFull, statusError:
		return StyleError
	case statusMemory:
		return StyleAccent
	default:
		return StyleWarning
	}
}
