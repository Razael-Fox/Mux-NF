package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain stubs Termux's settings reload: the real command broadcasts to the
// Termux app and can block forever outside a device.
//
// The environment is normalized so that animation ticks are never nil
// due to TERM=dumb or MUX_NF_REDUCED_MOTION being set in the outer
// environment. This ensures tests are hermetic and pass regardless of
// the terminal they run in.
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

	// Normalize terminal environment so animation ticks are never nil
	// due to TERM=dumb or MUX_NF_REDUCED_MOTION being set.
	if term := os.Getenv("TERM"); term == "" || term == "dumb" {
		os.Setenv("TERM", "xterm-256color")
	}
	os.Unsetenv("MUX_NF_REDUCED_MOTION")

	os.Exit(m.Run())
}
