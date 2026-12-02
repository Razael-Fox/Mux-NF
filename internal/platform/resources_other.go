//go:build !unix

package platform

import "errors"

// FreeDiskBytes is unavailable on this platform.
func FreeDiskBytes(string) (uint64, error) {
	return 0, errors.New("free disk space is not supported on this platform")
}

// AvailableMemoryBytes is unavailable on this platform.
func AvailableMemoryBytes() (uint64, error) {
	return 0, errors.New("available memory is not supported on this platform")
}
