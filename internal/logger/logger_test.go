package logger

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReadClear(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "logs", "logs.txt")

	Write(logPath, "Downloaded FiraCode.zip successfully.")
	Write(logPath, "Failed to download Hack.zip: timeout")

	lines := Read(logPath)
	if len(lines) != 2 {
		t.Fatalf("expected 2 log lines, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "Downloaded FiraCode.zip successfully.") {
		t.Fatalf("unexpected first line: %q", lines[0])
	}

	if err := Clear(logPath); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	if after := Read(logPath); len(after) != 0 {
		t.Fatalf("expected 0 lines after clear, got %d", len(after))
	}
}
