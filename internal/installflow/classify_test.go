package installflow

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestClassify(t *testing.T) {
	opErr := &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}
	tests := []struct {
		name string
		err  error
		kind FailureKind
		msg  string
	}{
		{"disk full", fmt.Errorf("write out.ttf: %w", syscall.ENOSPC), KindDiskFull, "Disk full — no space left; free up space and retry"},
		{"memory", syscall.ENOMEM, KindMemory, "Low memory — system out of RAM; close other apps and retry"},
		{"offline refused", opErr, KindOffline, "Offline — cannot reach GitHub; check your connection and retry"},
		{"offline dns", &net.DNSError{Err: "no such host", Name: "github.com"}, KindOffline, "Offline — cannot reach GitHub; check your connection and retry"},
		{"offline timeout", os.ErrDeadlineExceeded, KindOffline, "Offline — cannot reach GitHub; check your connection and retry"},
		{"offline unreachable", fmt.Errorf("write: %w", syscall.ENETUNREACH), KindOffline, "Offline — cannot reach GitHub; check your connection and retry"},
		{"canceled not offline", fmt.Errorf("request: %w", context.Canceled), KindError, "Error"},
		{"generic keeps reason", errors.New("open zip: invalid format"), KindError, "Error — open zip: invalid format"},
		{"empty reason", errors.New("   "), KindError, "Error — unknown error"},
		{"wrapped enoent not offline", fmt.Errorf("open font.zip: %w", syscall.ENOENT), KindError, "Error — open font.zip: no such file or directory"},
		{"wrapped eacces not offline", fmt.Errorf("write font: %w", syscall.EACCES), KindError, "Error — write font: permission denied"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Classify(tc.err); got != tc.kind {
				t.Fatalf("Classify = %v, want %v", got, tc.kind)
			}
			f := ClassifyFailure(tc.err)
			if f == nil {
				t.Fatal("ClassifyFailure returned nil for non-nil error")
			}
			if f.Kind != tc.kind {
				t.Fatalf("Failure.Kind = %v, want %v", f.Kind, tc.kind)
			}
			if tc.msg == "Error" {
				if !strings.HasPrefix(f.Msg, "Error") {
					t.Fatalf("Msg = %q, want Error prefix", f.Msg)
				}
			} else if f.Msg != tc.msg {
				t.Fatalf("Msg = %q, want %q", f.Msg, tc.msg)
			}
			if !errors.Is(f, tc.err) {
				t.Fatalf("Failure should unwrap to original error %v", tc.err)
			}
			if f.Error() != f.Msg {
				t.Fatalf("Error() = %q, want Msg %q", f.Error(), f.Msg)
			}
		})
	}
}

func TestClassifyNil(t *testing.T) {
	if f := ClassifyFailure(nil); f != nil {
		t.Fatalf("ClassifyFailure(nil) = %v, want nil", f)
	}
	if got := Classify(nil); got != KindError {
		t.Fatalf("Classify(nil) = %v, want KindError", got)
	}
}

func TestIsConnectivityError(t *testing.T) {
	if IsConnectivityError(fmt.Errorf("Get %q: %w", "https://x", context.Canceled)) {
		t.Fatal("context canceled must not be reported as offline")
	}
	if !IsConnectivityError(&net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}) {
		t.Fatal("op error should be connectivity")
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
		if got := HumanBytes(in); got != want {
			t.Fatalf("HumanBytes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestDiskSpaceFailure(t *testing.T) {
	orig := FreeDiskBytes
	t.Cleanup(func() { FreeDiskBytes = orig })

	FreeDiskBytes = func(string) (uint64, error) { return 1 << 20, nil }
	f := DiskSpaceFailure(t.TempDir(), 8<<20)
	if f == nil || f.Kind != KindDiskFull {
		t.Fatalf("expected KindDiskFull failure, got %v", f)
	}
	for _, want := range []string{"Disk full", "need", "free"} {
		if !strings.Contains(f.Msg, want) {
			t.Fatalf("message %q should contain %q", f.Msg, want)
		}
	}

	FreeDiskBytes = func(string) (uint64, error) { return 1 << 30, nil }
	if f := DiskSpaceFailure(t.TempDir(), 8<<20); f != nil {
		t.Fatalf("did not expect failure with plenty of room, got %v", f)
	}

	FreeDiskBytes = func(string) (uint64, error) { return 0, errors.New("unsupported") }
	if f := DiskSpaceFailure(t.TempDir(), 8<<20); f != nil {
		t.Fatalf("probe error must not block, got %v", f)
	}

	FreeDiskBytes = func(string) (uint64, error) { return 0, nil }
	if f := DiskSpaceFailure(t.TempDir(), 0); f != nil {
		t.Fatalf("unknown archive size must not block, got %v", f)
	}
}

func TestMemoryPressureFailure(t *testing.T) {
	orig := AvailableMemoryBytes
	t.Cleanup(func() { AvailableMemoryBytes = orig })

	AvailableMemoryBytes = func() (uint64, error) { return 4 << 20, nil }
	f := MemoryPressureFailure()
	if f == nil || f.Kind != KindMemory {
		t.Fatalf("expected KindMemory failure, got %v", f)
	}
	if !strings.Contains(f.Msg, "Low memory") || !strings.Contains(f.Msg, "RAM") {
		t.Fatalf("message %q should explain memory pressure", f.Msg)
	}

	AvailableMemoryBytes = func() (uint64, error) { return 1 << 30, nil }
	if f := MemoryPressureFailure(); f != nil {
		t.Fatalf("did not expect low-memory failure with plenty of RAM, got %v", f)
	}

	AvailableMemoryBytes = func() (uint64, error) { return 0, errors.New("unsupported") }
	if f := MemoryPressureFailure(); f != nil {
		t.Fatalf("probe error must not block, got %v", f)
	}
}
