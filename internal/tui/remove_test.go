package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func TestRemoveCachedFontFlow(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	termuxDir := filepath.Join(dir, ".termux")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(termuxDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fontBytes := []byte("active-font-bytes")
	if err := os.WriteFile(filepath.Join(termuxDir, "font.ttf"), fontBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	writeFontZip(t, filepath.Join(cache, "A.zip"), map[string]string{"A-Regular.ttf": string(fontBytes)})
	writeFontZip(t, filepath.Join(cache, "B.zip"), map[string]string{"B-Regular.ttf": "other"})
	if err := os.WriteFile(filepath.Join(cache, "B.zip.part"), []byte("leftover"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := platform.Config{
		Platform:   platform.Termux,
		CacheDir:   cache,
		FontDest:   filepath.Join(termuxDir, "font.ttf"),
		ConfigFile: filepath.Join(dir, "config.json"),
		LogFile:    filepath.Join(dir, "logs.txt"),
	}
	app := NewApp(cfg, "2.6.0")
	mm, _ := app.Update(menuSelectedMsg{action: ActionRemove})
	app = mm.(AppModel)
	if app.screen != screenRemoveSelect {
		t.Fatalf("screen = %v, want screenRemoveSelect", app.screen)
	}
	if !strings.Contains(app.fontList.title, "Remove") {
		t.Fatalf("unexpected list title %q", app.fontList.title)
	}

	names := []string{"A.zip", "B.zip"}
	active := installer.ActiveCachedZips(cfg, cache, names)
	if !active["A.zip"] || active["B.zip"] {
		t.Fatalf("active map = %v, want only A.zip", active)
	}
	mm, _ = app.Update(activeFontMsg{active: active})
	app = mm.(AppModel)
	if !strings.Contains(ansi.Strip(app.View()), "active") {
		t.Fatalf("active marker missing from remove list:\n%s", app.View())
	}

	// Enter on the active font must be blocked with a clear message.
	mm, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = mm.(AppModel)
	mm, _ = app.Update(cmd())
	app = mm.(AppModel)
	if app.screen != screenRemoveSelect {
		t.Fatalf("active font removal was not blocked, screen=%v", app.screen)
	}
	if !strings.Contains(app.errorBanner, "active font") {
		t.Fatalf("expected active-font error banner, got %q", app.errorBanner)
	}
	if _, err := os.Stat(filepath.Join(cache, "A.zip")); err != nil {
		t.Fatalf("active archive must remain: %v", err)
	}

	// Move to B.zip and confirm removal.
	mm, _ = app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app = mm.(AppModel)
	mm, cmd = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = mm.(AppModel)
	mm, cmd = app.Update(cmd())
	app = mm.(AppModel)
	if app.screen != screenRemoveConfirm {
		t.Fatalf("screen = %v, want screenRemoveConfirm", app.screen)
	}
	if app.pendingRemove != "B.zip" || !strings.Contains(app.confirm.message, "B.zip") {
		t.Fatalf("unexpected removal target %q / confirm %q", app.pendingRemove, app.confirm.message)
	}

	mm, cmd = app.Update(confirmResultMsg{confirmed: true})
	app = mm.(AppModel)
	if app.screen != screenRemoving || cmd == nil {
		t.Fatalf("screen = %v cmd nil = %v, want screenRemoving with cmd", app.screen, cmd == nil)
	}

	msg := removeCachedFontCmd(cfg.CacheDir, cfg.LogFile, "B.zip")()
	removed, ok := msg.(cacheEntryRemovedMsg)
	if !ok || removed.err != nil {
		t.Fatalf("remove cmd = %#v, want successful cacheEntryRemovedMsg", msg)
	}
	mm, _ = app.Update(removed)
	app = mm.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("screen = %v, want screenMenu", app.screen)
	}
	if !strings.Contains(app.statusBanner, "B.zip") {
		t.Fatalf("expected success banner, got %q", app.statusBanner)
	}
	if _, err := os.Stat(filepath.Join(cache, "A.zip")); err != nil {
		t.Fatalf("other cached archive must remain: %v", err)
	}
	for _, name := range []string{"B.zip", "B.zip.part"} {
		if _, err := os.Stat(filepath.Join(cache, name)); !os.IsNotExist(err) {
			t.Fatalf("%s should have been removed, stat err=%v", name, err)
		}
	}
}

func TestRemoveSelectEscReturnsToOrigin(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFontZip(t, filepath.Join(cache, "B.zip"), map[string]string{"B-Regular.ttf": "other"})
	cfg := platform.Config{Platform: platform.Linux, CacheDir: cache, LogFile: filepath.Join(dir, "logs.txt")}

	app := NewApp(cfg, "2.6.0")
	mm, _ := app.Update(menuSelectedMsg{action: ActionRemove})
	app = mm.(AppModel)
	if app.screen != screenRemoveSelect {
		t.Fatalf("screen = %v, want screenRemoveSelect", app.screen)
	}
	mm, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEscape})
	app = mm.(AppModel)
	if cmd == nil {
		t.Fatal("expected back command on Esc")
	}
	if _, ok := cmd().(backMsg); !ok {
		t.Fatalf("expected backMsg from Esc, got %T", cmd())
	}
	mm, _ = app.Update(backMsg{})
	if mm.(AppModel).screen != screenMenu {
		t.Fatalf("screen after backMsg = %v, want screenMenu", mm.(AppModel).screen)
	}
}

func TestRemoveCachedFontCmdRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "outside.zip")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	msg := removeCachedFontCmd(cache, filepath.Join(dir, "logs.txt"), "../outside.zip")()
	removed, ok := msg.(cacheEntryRemovedMsg)
	if !ok || removed.err == nil {
		t.Fatalf("expected error for path traversal, got %#v", msg)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("outside file must not be touched: %v", err)
	}
}
