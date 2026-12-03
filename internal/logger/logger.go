package logger

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var mu sync.Mutex

// Write appends a timestamped log entry to logFile.
func Write(logFile, message string) {
	if logFile == "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()

	_ = os.MkdirAll(filepath.Dir(logFile), 0o755)
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()

	ts := time.Now().Format("2006-01-02 15:04:05")
	_, _ = f.WriteString(ts + "  " + message + "\n")
}

// Read returns all non-empty log lines from logFile.
func Read(logFile string) []string {
	if logFile == "" {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(logFile)
	if err != nil {
		return nil
	}
	raw := strings.Split(string(data), "\n")
	lines := make([]string, 0, len(raw))
	for _, line := range raw {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

// Clear truncates the log file.
func Clear(logFile string) error {
	if logFile == "" {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()

	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		return nil
	}
	return os.WriteFile(logFile, []byte{}, 0o644)
}
