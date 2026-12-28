package installflow

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain stubs Termux's settings reload: the real command broadcasts to the
// Termux app and can block forever outside a device.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "mux-nf-stub-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(dir)
	stub := filepath.Join(dir, "termux-reload-settings")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.Exit(m.Run())
}
