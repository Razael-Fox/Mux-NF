package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Razael-Fox/Mux-NF/internal/installflow"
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

// OS resource probes, overridable in tests. syncProbes mirrors them into
// installflow, which owns the shared preflight/classify logic.
var (
	freeDiskBytes        = platform.FreeDiskBytes
	availableMemoryBytes = platform.AvailableMemoryBytes
)

func syncProbes() {
	installflow.FreeDiskBytes = freeDiskBytes
	installflow.AvailableMemoryBytes = availableMemoryBytes
}

// failureKindToStatus maps a shared installflow failure kind onto the TUI
// status kind used for rendering.
func failureKindToStatus(kind installflow.FailureKind) statusKind {
	switch kind {
	case installflow.KindDiskFull:
		return statusDiskFull
	case installflow.KindMemory:
		return statusMemory
	case installflow.KindOffline:
		return statusOffline
	default:
		return statusError
	}
}

// classifyFailure maps a download/install error to a status state and a clear,
// user-facing explanation. The message always says what went wrong and, for
// offline/disk/memory cases, why.
func classifyFailure(err error) (statusKind, string) {
	f := installflow.ClassifyFailure(err)
	if f == nil {
		return statusInfo, ""
	}
	return failureKindToStatus(f.Kind), f.Msg
}

// failureStatus maps a classified installflow failure onto a status kind and
// message for event emission.
func failureStatus(err error) (statusKind, string) {
	if f, ok := err.(*installflow.Failure); ok && f != nil {
		return failureKindToStatus(f.Kind), f.Msg
	}
	return classifyFailure(err)
}

// isConnectivityError reports whether err looks like a network problem rather
// than a bug or a bad archive.
func isConnectivityError(err error) bool {
	return installflow.IsConnectivityError(err)
}

// diskSpaceFailure returns a clear message when the download cache filesystem
// does not have room for the archive plus a safety margin.
func diskSpaceFailure(dir string, archiveSize int64) (string, bool) {
	syncProbes()
	if f := installflow.DiskSpaceFailure(dir, archiveSize); f != nil {
		return f.Msg, true
	}
	return "", false
}

// memoryPressureFailure returns a clear message when the OS reports too little
// available RAM to continue safely.
func memoryPressureFailure() (string, bool) {
	syncProbes()
	if f := installflow.MemoryPressureFailure(); f != nil {
		return f.Msg, true
	}
	return "", false
}

// humanBytes formats a byte count for the status line.
func humanBytes(n uint64) string {
	return installflow.HumanBytes(n)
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
