package installflow

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"syscall"
)

// FailureKind represents the kind of failure that occurred.
type FailureKind int

const (
	// KindDiskFull indicates the device is out of disk space.
	KindDiskFull FailureKind = iota
	// KindMemory indicates the system is low on available memory.
	KindMemory
	// KindOffline indicates the system cannot reach the network/remote host.
	KindOffline
	// KindError is the default catch-all for other errors.
	KindError
)

// Failure represents a classified failure with a kind, message, and underlying error.
type Failure struct {
	Kind FailureKind
	Msg  string
	Err  error
}

// Error implements the error interface.
func (f Failure) Error() string {
	return f.Msg
}

// Unwrap implements the error interface, returning the underlying error.
func (f Failure) Unwrap() error {
	return f.Err
}

// Classify maps an error to a FailureKind.
// nil errors return KindError.
func Classify(err error) FailureKind {
	if err == nil {
		return KindError
	}
	switch {
	case errors.Is(err, syscall.ENOSPC):
		return KindDiskFull
	case errors.Is(err, syscall.ENOMEM):
		return KindMemory
	case isConnectivityError(err):
		return KindOffline
	default:
		return KindError
	}
}

// ClassifyFailure returns a Failure for the given error, or nil if err is nil.
// The Failure's Msg is set to the exact user-facing message corresponding to the kind.
// Message strings are EXACTLY as status.go:
//
//	"Disk full — no space left; free up space and retry"
//	"Low memory — system out of RAM; close other apps and retry"
//	"Offline — cannot reach GitHub; check your connection and retry"
//	"Error — "+trimmed reason ("unknown error" if empty).
func ClassifyFailure(err error) *Failure {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, syscall.ENOSPC):
		return &Failure{
			Kind: KindDiskFull,
			Msg:  "Disk full — no space left; free up space and retry",
			Err:  err,
		}
	case errors.Is(err, syscall.ENOMEM):
		return &Failure{
			Kind: KindMemory,
			Msg:  "Low memory — system out of RAM; close other apps and retry",
			Err:  err,
		}
	case isConnectivityError(err):
		return &Failure{
			Kind: KindOffline,
			Msg:  "Offline — cannot reach GitHub; check your connection and retry",
			Err:  err,
		}
	default:
		reason := strings.TrimSpace(err.Error())
		if reason == "" {
			reason = "unknown error"
		}
		return &Failure{
			Kind: KindError,
			Msg:  "Error — " + reason,
			Err:  err,
		}
	}
}

// IsConnectivityError reports whether err looks like a network problem rather
// than a bug or a bad archive. context.Canceled is NOT connectivity.
func IsConnectivityError(err error) bool {
	return isConnectivityError(err)
}

func isConnectivityError(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		// Do not treat syscall.Errno as connectivity via the net.Error shortcut.
		// The explicit errno list below covers real connectivity errnos (ECONNREFUSED,
		// ECONNRESET, ENETUNREACH, EHOSTUNREACH, ETIMEDOUT). syscall.Errno values
		// such as ENOENT/EACCES satisfy net.Error via Timeout()/Temporary() and must
		// not be treated as connectivity here — they fall through to the explicit list
		// below and correctly classify as KindError.
		if _, ok := netErr.(syscall.Errno); ok {
			// fall through to explicit errno list
		} else {
			return true
		}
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
