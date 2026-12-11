package tui

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/muesli/termenv"
)

func TestClassifyFailureKinds(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		kind     statusKind
		contains string
	}{
		{"offline", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, statusOffline, "Offline"},
		{"offline dns", &net.DNSError{Err: "no such host", Name: "github.com"}, statusOffline, "Offline"},
		{"offline timeout", os.ErrDeadlineExceeded, statusOffline, "Offline"},
		{"offline unreachable", fmt.Errorf("write: %w", syscall.ENETUNREACH), statusOffline, "Offline"},
		{"disk full", fmt.Errorf("write out.ttf: %w", syscall.ENOSPC), statusDiskFull, "Disk full"},
		{"memory", syscall.ENOMEM, statusMemory, "Low memory"},
		{"canceled is not offline", fmt.Errorf("request: %w", context.Canceled), statusError, "Error"},
		{"generic error keeps reason", errors.New("open zip: invalid format"), statusError, "open zip: invalid format"},
		{"empty error", errors.New("   "), statusError, "unknown error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			kind, msg := classifyFailure(tc.err)
			if kind != tc.kind {
				t.Fatalf("kind = %v, want %v (msg=%q)", kind, tc.kind, msg)
			}
			if !strings.Contains(msg, tc.contains) {
				t.Fatalf("message %q does not mention %q", msg, tc.contains)
			}
		})
	}
	if kind, _ := classifyFailure(nil); kind != statusInfo {
		t.Fatalf("nil error should be statusInfo, got %v", kind)
	}
}

func TestIsConnectivityErrorSkipsCancel(t *testing.T) {
	if isConnectivityError(fmt.Errorf("Get %q: %w", "https://x", context.Canceled)) {
		t.Fatal("context canceled must not be reported as offline")
	}
}

func TestDiskSpaceFailure(t *testing.T) {
	orig := freeDiskBytes
	t.Cleanup(func() { freeDiskBytes = orig })

	freeDiskBytes = func(string) (uint64, error) { return 1 << 20, nil } // 1 MiB free
	msg, bad := diskSpaceFailure(t.TempDir(), 8<<20)
	if !bad {
		t.Fatal("expected a disk-space failure when free < needed")
	}
	for _, want := range []string{"Disk full", "need", "free"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message %q should contain %q", msg, want)
		}
	}

	freeDiskBytes = func(string) (uint64, error) { return 1 << 30, nil }
	if _, bad := diskSpaceFailure(t.TempDir(), 8<<20); bad {
		t.Fatal("did not expect a disk-space failure with plenty of room")
	}

	freeDiskBytes = func(string) (uint64, error) { return 0, errors.New("unsupported") }
	if _, bad := diskSpaceFailure(t.TempDir(), 8<<20); bad {
		t.Fatal("a probe error must not block; assume space is available")
	}

	freeDiskBytes = func(string) (uint64, error) { return 0, nil }
	if _, bad := diskSpaceFailure(t.TempDir(), 0); bad {
		t.Fatal("unknown archive size must not block")
	}
}

func TestMemoryPressureFailure(t *testing.T) {
	orig := availableMemoryBytes
	t.Cleanup(func() { availableMemoryBytes = orig })

	availableMemoryBytes = func() (uint64, error) { return 4 << 20, nil }
	msg, bad := memoryPressureFailure()
	if !bad {
		t.Fatal("expected a low-memory failure")
	}
	if !strings.Contains(msg, "Low memory") || !strings.Contains(msg, "RAM") {
		t.Fatalf("message %q should explain memory pressure", msg)
	}

	availableMemoryBytes = func() (uint64, error) { return 1 << 30, nil }
	if _, bad := memoryPressureFailure(); bad {
		t.Fatal("did not expect low-memory failure with plenty of RAM")
	}

	availableMemoryBytes = func() (uint64, error) { return 0, errors.New("unsupported") }
	if _, bad := memoryPressureFailure(); bad {
		t.Fatal("a probe error must not block")
	}
}

func TestHumanBytes(t *testing.T) {
	cases := map[uint64]string{
		0:         "0 B",
		512:       "512 B",
		1024:      "1.0 KB",
		1 << 20:   "1.0 MB",
		3<<20 + 1: "3.0 MB",
		1 << 30:   "1.0 GB",
	}
	for in, want := range cases {
		if got := humanBytes(in); got != want {
			t.Fatalf("humanBytes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestStatusKindFromStatus(t *testing.T) {
	cases := map[string]statusKind{
		"Downloading...":                         statusDownloading,
		"Offline — cannot reach GitHub":          statusOffline,
		"Disk full — no space left":              statusDiskFull,
		"Low memory — only 4.0 MB RAM available": statusMemory,
		"Error — open zip: invalid format":       statusError,
		"Extracting & installing...":             statusInfo,
		"Installed":                              statusInfo,
	}
	for status, want := range cases {
		if got := statusKindFromStatus(status); got != want {
			t.Fatalf("statusKindFromStatus(%q) = %v, want %v", status, got, want)
		}
	}
}

func TestEveryAnimatedStatusHasTheme(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	kinds := []statusKind{statusDownloading, statusOffline, statusDiskFull, statusMemory, statusError}
	seen := map[string]bool{}
	for _, k := range kinds {
		if !k.animates() {
			t.Fatalf("kind %v should animate", k)
		}
		theme, ok := statusThemes[k]
		if !ok {
			t.Fatalf("kind %v has no theme", k)
		}
		text := "Downloading..."
		switch k {
		case statusOffline:
			text = "Offline — cannot reach GitHub, check your internet connection and retry"
		case statusDiskFull:
			text = "Disk full — no space left; free up space and retry"
		case statusMemory:
			text = "Low memory — close other apps and retry"
		case statusError:
			text = "Error — open zip: invalid format"
		}
		out := renderStatusText(k, text, 7)
		if ansi.Strip(out) != text {
			t.Fatalf("kind %v changed the text: %q", k, ansi.Strip(out))
		}
		// Distinct states must render differently for the same input/frame.
		key := out
		if seen[key] {
			t.Fatalf("kind %v renders identically to another state", k)
		}
		seen[key] = true
		_ = theme
	}
	if statusInfo.animates() {
		t.Fatal("statusInfo must not animate")
	}
}

func TestAnimatedFramesDiffer(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	for _, k := range []statusKind{statusDownloading, statusOffline, statusDiskFull, statusMemory, statusError} {
		animated := false
		var prev string
		for frame := 0; frame <= 48; frame++ {
			out := renderStatusText(k, "Downloading...", frame)
			if ansi.Strip(out) != "Downloading..." {
				t.Fatalf("kind %v changes text while animating", k)
			}
			if frame > 0 && out != prev {
				animated = true
			}
			prev = out
		}
		if !animated {
			t.Fatalf("kind %v does not animate between frames", k)
		}
	}
}

func progressWithStatus(kind statusKind, status string, failed bool) progressModel {
	m := newProgressModel(platform.Config{Platform: platform.Linux}, []github.FontAsset{{Name: "Hack.zip"}}, 80, 24)
	state := itemActive
	if failed {
		state = itemFailed
	}
	m, _ = m.Update(progressMsg(processEvent{index: 0, state: state, status: status, kind: kind, progress: 0.5}))
	return m
}

func TestProgressRendersDistinctStatusStates(t *testing.T) {
	cases := []struct {
		kind   statusKind
		status string
	}{
		{statusOffline, "Offline — cannot reach GitHub, check your internet connection and retry"},
		{statusDiskFull, "Disk full — no space left; free up space and retry"},
		{statusMemory, "Low memory — only 4.0 MB RAM available; close other apps and retry"},
		{statusError, "Error — open zip: invalid format"},
	}
	for _, tc := range cases {
		m := progressWithStatus(tc.kind, tc.status, true)
		view := ansi.Strip(m.View())
		if !strings.Contains(view, strings.SplitN(tc.status, " — ", 2)[0]) {
			t.Fatalf("kind %v missing status in view:\n%s", tc.kind, view)
		}
		if !m.glowActive {
			t.Fatalf("kind %v should keep the animation active", tc.kind)
		}
	}
}

func TestProgressFinishedKeepsClearFailureReason(t *testing.T) {
	m := progressWithStatus(statusDiskFull, "Disk full — free up space and retry (need 100.0 MB, only 1.0 MB free)", true)
	m, _ = m.Update(progressMsg(processEvent{state: itemDone, status: "Completed!", progress: 1, allDone: true}))
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Disk full") || !strings.Contains(view, "free up space") {
		t.Fatalf("finished error view lost the reason:\n%s", view)
	}
	if m.statusKind != statusDiskFull {
		t.Fatalf("expected statusDiskFull at finish, got %v", m.statusKind)
	}
}

func TestProcessQueueEmitsDiskFullWithoutDownloading(t *testing.T) {
	orig := freeDiskBytes
	t.Cleanup(func() { freeDiskBytes = orig })
	freeDiskBytes = func(string) (uint64, error) { return 1 << 20, nil }

	dir := t.TempDir()
	ch := make(chan processEvent, 16)
	go runProcessQueue(t.Context(), platform.Config{Platform: platform.Linux, CacheDir: dir, LogFile: filepath.Join(dir, "log.txt")},
		[]github.FontAsset{{Name: "FiraCode.zip", DownloadURL: "http://127.0.0.1:0/nope", Size: 64 << 20}},
		make(chan string, 1), make(chan bool, 1), true, true, nil, ch)

	var events []processEvent
	for ev := range ch {
		events = append(events, ev)
	}

	failed := false
	for _, ev := range events {
		if ev.kind == statusDiskFull && ev.state == itemFailed {
			failed = true
			if !strings.Contains(ev.status, "Disk full") || !strings.Contains(ev.status, "free up space") {
				t.Fatalf("disk-full message not clear: %q", ev.status)
			}
		}
		if ev.status == "Downloading..." {
			t.Fatal("must not start downloading when the disk is full")
		}
	}
	if !failed {
		t.Fatalf("expected a statusDiskFull event, got %+v", events)
	}
}
