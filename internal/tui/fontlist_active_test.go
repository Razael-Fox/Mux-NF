package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func TestSwitchListMarksActiveTermuxFont(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	termuxDir := filepath.Join(dir, ".termux")
	if err := os.MkdirAll(termuxDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fontBytes := []byte("real font bytes")
	if err := os.WriteFile(filepath.Join(termuxDir, "font.ttf"), fontBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	writeFontZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{"FiraCode-Regular.ttf": string(fontBytes)})
	writeFontZip(t, filepath.Join(cache, "Meslo.zip"), map[string]string{"Meslo.ttf": "other"})

	cached, err := github.ListCached(cache)
	if err != nil {
		t.Fatal(err)
	}

	cfg := platform.Config{Platform: platform.Termux, CacheDir: cache, FontDest: filepath.Join(termuxDir, "font.ttf")}
	m := newFontListModel("Select a Cached Font to Activate", cached, false, 80, 24)
	names := make([]string, 0, len(cached))
	for _, f := range cached {
		names = append(names, f.Name)
	}
	m.active = installer.ActiveCachedZips(cfg, cfg.CacheDir, names)

	view := ansi.Strip(m.View())
	// The active archive is flagged; the other is not.
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "FiraCode.zip") {
			if !strings.Contains(line, "active") {
				t.Fatalf("active font not marked on its line: %q\n%s", line, view)
			}
		}
		if strings.Contains(line, "Meslo.zip") && strings.Contains(line, "active") {
			t.Fatalf("non-active font wrongly marked active: %q", line)
		}
	}
	if !strings.Contains(view, "active") {
		t.Fatalf("no active marker in view:\n%s", view)
	}
}
