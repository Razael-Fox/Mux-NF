package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/backup"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func testProfileConfig(t *testing.T) (platform.Config, string) {
	t.Helper()
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFontZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular",
		"FiraCodeNerdFont-Bold.ttf":    "bold",
	})
	cfg := platform.Config{
		Platform:   platform.Termux,
		CacheDir:   cache,
		FontDest:   filepath.Join(dir, ".termux", "font.ttf"),
		ConfigFile: filepath.Join(dir, "config.json"),
		LogFile:    filepath.Join(dir, "logs.txt"),
	}
	return cfg, dir
}

func TestProfilePickSelectAllTogglesFiltered(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}
	m := newProfileFlow(flowBackup, cfg, "2.3.2", 80, 24)
	m.rows = []faceRow{
		{name: "A.ttf", archive: "A.zip", size: 1},
		{name: "B.ttf", archive: "B.zip", size: 1},
		{name: "C.ttf", archive: "C.zip", size: 1},
	}
	m.applyFilter()

	m, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if len(m.selected) != 3 {
		t.Fatalf("expected all 3 selected, got %v", m.selected)
	}
	if !strings.Contains(m.View(), "[A] All") {
		t.Fatalf("expected select-all hint in footer:\n%s", m.View())
	}

	m, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if len(m.selected) != 0 {
		t.Fatalf("expected selection cleared, got %v", m.selected)
	}
}

func TestProfilePickEscClearsConfirmedFilterBeforeBack(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}
	m := newProfileFlow(flowBackup, cfg, "2.3.2", 80, 24)
	m.rows = []faceRow{
		{name: "Alpha.ttf", archive: "A.zip", size: 1},
		{name: "Beta.ttf", archive: "B.zip", size: 1},
	}
	m.search.SetValue("Alpha")
	m.applyFilter()

	// Select all within the filter, then Esc: filter clears, selection stays.
	m, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if len(m.selected) != 1 {
		t.Fatalf("expected only filtered face selected, got %v", m.selected)
	}
	m, escCmd := m.handleKey(tea.KeyMsg{Type: tea.KeyEscape})
	if m.step != stepPick || m.search.Value() != "" || len(m.filtered) != 2 {
		t.Fatalf("expected filter cleared on pick step, step=%v value=%q filtered=%d", m.step, m.search.Value(), len(m.filtered))
	}
	if escCmd != nil {
		t.Fatalf("expected no command when clearing filter, got %v", escCmd)
	}
	if len(m.selected) != 1 {
		t.Fatalf("expected selection kept after clearing filter, got %v", m.selected)
	}

	// Second Esc (no filter left) goes back.
	_, escCmd = m.handleKey(tea.KeyMsg{Type: tea.KeyEscape})
	if escCmd == nil {
		t.Fatal("expected back command on second Esc")
	}
	if _, ok := escCmd().(backMsg); !ok {
		t.Fatalf("expected backMsg on second Esc, got %T", escCmd())
	}
}

func TestProfileFlowBackupExports(t *testing.T) {
	cfg, dir := testProfileConfig(t)
	m := newProfileFlow(flowBackup, cfg, "2.3.2", 80, 24)
	m.loadFaces()
	if len(m.rows) != 2 {
		t.Fatalf("expected 2 faces, got %d", len(m.rows))
	}

	// Nothing selected: inline error, still on the picker.
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepPick || !strings.Contains(m.errMsg, "at least one") {
		t.Fatalf("expected inline error on empty selection, step=%v err=%q", m.step, m.errMsg)
	}

	for _, row := range m.rows {
		m.selected[row.name] = true
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepFolder {
		t.Fatalf("expected folder step, got %v", m.step)
	}

	// Empty folder: a clear message, never "Cannot write to .".
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepFolder || m.errMsg != "Enter a folder path." {
		t.Fatalf("expected empty-folder message, step=%v err=%q", m.step, m.errMsg)
	}

	out := filepath.Join(dir, "out")
	m.folderInput.SetValue(out)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepConfirm {
		t.Fatalf("expected confirm step, got %v (err %q)", m.step, m.errMsg)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepWorking {
		t.Fatalf("expected working step, got %v", m.step)
	}
	m, _ = m.Update(m.exportCmd()())
	if m.step != stepResult || !strings.Contains(m.resultTitle, "exported") {
		t.Fatalf("unexpected result: step=%v title=%q detail=%v", m.step, m.resultTitle, m.resultDetail)
	}
	entries, err := os.ReadDir(out)
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "mux-nf-backup-") {
		t.Fatalf("backup artifact missing: %v %v", entries, err)
	}
}

func TestProfileMarqueeOnlyForTruncatedHighlightedRow(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}
	m := newProfileFlow(flowBackup, cfg, "2.3.2", 40, 24)
	m.rows = []faceRow{{name: "FiraCodeNerdFontMono-Retina.ttf", archive: "FiraCode.zip", size: 2_600_000}}
	m.applyFilter()

	// Long highlighted row: scroll loop starts.
	if cmd := m.ensureMarquee(); !m.marqueeActive || cmd == nil {
		t.Fatalf("expected marquee for a truncated highlighted row, active=%v cmd=%v", m.marqueeActive, cmd)
	}
	highlighted := ansi.Strip(m.rowContent(m.rows[0], true))
	if strings.Contains(highlighted, "…") {
		t.Fatalf("highlighted row should scroll, not truncate: %q", highlighted)
	}
	if static := ansi.Strip(m.rowContent(m.rows[0], false)); !strings.HasSuffix(static, "…") {
		t.Fatalf("non-highlighted row should stay truncated: %q", static)
	}

	// The round selection marker is anchored: it never scrolls away.
	m.selected[m.rows[0].name] = true
	for frame := 0; frame < 40; frame++ {
		m.marqueeFrame = frame
		got := ansi.Strip(m.rowContent(m.rows[0], true))
		if !strings.HasPrefix(got, "● ") {
			t.Fatalf("selection marker scrolled away at frame %d: %q", frame, got)
		}
	}

	// A resize re-evaluates the same row: wide fits, narrow scrolls.
	m.setSize(120, 24)
	m.marqueeRunning = false
	if cmd := m.ensureMarquee(); m.marqueeActive || cmd != nil {
		t.Fatalf("wide terminal must fit the row, active=%v cmd=%v", m.marqueeActive, cmd)
	}
	m.setSize(40, 24)
	if cmd := m.ensureMarquee(); !m.marqueeActive || cmd == nil {
		t.Fatalf("narrow terminal must start the scroll, active=%v cmd=%v", m.marqueeActive, cmd)
	}

	// Short row: nothing to scroll, no tick loop.
	m.rows = []faceRow{{name: "A.ttf", size: 1}}
	m.applyFilter()
	m.marqueeRunning = false
	if cmd := m.ensureMarquee(); m.marqueeActive || cmd != nil {
		t.Fatalf("short row must not animate, active=%v cmd=%v", m.marqueeActive, cmd)
	}
}

func TestConfirmKeepsArchiveOrder(t *testing.T) {
	m := newProfileFlow(flowBackup, platform.Config{}, "2.3.2", 80, 24)
	m.rows = []faceRow{
		{name: "Alpha-Regular.ttf", archive: "Alpha.zip"},
		{name: "Beta-Regular.ttf", archive: "Beta.zip"},
		{name: "Alpha-Bold.ttf", archive: "Alpha.zip"},
	}
	for _, row := range m.rows {
		m.selected[row.name] = true
	}
	m.folderInput.SetValue("/tmp/out")

	// Repeated renders must agree: a map iteration would shuffle these.
	for i := 0; i < 20; i++ {
		if view := ansi.Strip(m.confirmView()); !strings.Contains(view, "From   : Alpha.zip, Beta.zip") {
			t.Fatalf("archive order changed on render %d:\n%s", i, view)
		}
	}
}

func TestCompletePaths(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"Download/fonts", "DCIM", ".hidden"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"Download/backup.zip", "Download/notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sep := string(filepath.Separator)

	// Prefix match is case-insensitive and dirs-only keeps just folders.
	got := completePaths(root+sep+"D", true)
	if len(got) != 2 || !strings.HasSuffix(got[0], sep) || !strings.HasSuffix(got[1], sep) {
		t.Fatalf("expected DCIM/ and Download/, got %v", got)
	}

	// A trailing slash lists the children; the import picker also offers zips.
	dirs := completePaths(filepath.Join(root, "Download")+sep, true)
	if len(dirs) != 1 || !strings.HasSuffix(dirs[0], "fonts"+sep) {
		t.Fatalf("expected only fonts/, got %v", dirs)
	}
	files := completePaths(filepath.Join(root, "Download")+sep, false)
	if len(files) != 2 || !strings.Contains(strings.Join(files, "\n"), "backup.zip") || strings.Contains(strings.Join(files, "\n"), "notes.txt") {
		t.Fatalf("expected fonts/ and backup.zip, got %v", files)
	}

	// Hidden entries stay hidden unless the prefix asks for them.
	for _, s := range completePaths(root+sep, true) {
		if strings.Contains(s, ".hidden") {
			t.Fatalf("hidden entry leaked: %v", s)
		}
	}
	if got := completePaths(root+sep+".", true); len(got) != 1 || !strings.Contains(got[0], ".hidden") {
		t.Fatalf("expected .hidden when typed, got %v", got)
	}
}

func TestFolderInputAutocompletes(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "mux-nf-backup"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := newProfileFlow(flowBackup, platform.Config{}, "2.3.2", 80, 24)
	m.step = stepFolder
	// An empty field must not list the process directory (the project).
	m.folderInput.SetValue("")
	m.refreshSuggestions()
	if len(m.suggestions) != 0 {
		t.Fatalf("empty input should suggest nothing, got %v", m.suggestions)
	}
	m.folderInput.SetValue(root + string(filepath.Separator))
	m.refreshSuggestions()
	if len(m.suggestions) != 1 || !strings.Contains(m.suggestions[0], "mux-nf-backup") {
		t.Fatalf("expected the folder suggestion, got %v", m.suggestions)
	}
	m.acceptSuggestion()
	if !strings.HasSuffix(m.folderInput.Value(), "mux-nf-backup"+string(filepath.Separator)) {
		t.Fatalf("Tab should write the completion, got %q", m.folderInput.Value())
	}
	if !strings.Contains(ansi.Strip(m.View()), "[Tab] Complete") {
		t.Fatal("completion hint missing from the footer")
	}
}

func TestInputsAcceptTyping(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}

	// The import path field is focused as soon as the flow opens.
	m := newProfileFlow(flowImport, cfg, "2.3.2", 80, 24)
	for _, r := range "/tmp/x.zip" {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if m.pathInput.Value() != "/tmp/x.zip" {
		t.Fatalf("path input ignored typing: %q", m.pathInput.Value())
	}

	// The folder field accepts typing once the picker moves to it.
	b := newProfileFlow(flowBackup, cfg, "2.3.2", 80, 24)
	b.rows = []faceRow{{name: "A.ttf", size: 1}}
	b.applyFilter()
	b.selected["A.ttf"] = true
	b, _ = b.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if b.step != stepFolder {
		t.Fatalf("expected folder step, got %v", b.step)
	}
	for _, r := range "/sdcard/" {
		b, _ = b.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if b.folderInput.Value() != "/sdcard/" {
		t.Fatalf("folder input ignored typing: %q", b.folderInput.Value())
	}
}

func TestProfileFlowViewUsesSharedChrome(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}
	m := newProfileFlow(flowImport, cfg, "2.3.2", 60, 24)

	path := ansi.Strip(m.View())
	for _, want := range []string{"Import Backup", "Backup file:", "[Tab] Complete", "[Enter] Open", "[Esc] Back", "╭"} {
		if !strings.Contains(path, want) {
			t.Fatalf("path view missing %q:\n%s", want, path)
		}
	}

	m.step = stepFolder
	m.folderInput.Focus()
	folder := ansi.Strip(m.View())
	for _, want := range []string{"Folder:", "[Enter] Continue", "created if it does not exist"} {
		if !strings.Contains(folder, want) {
			t.Fatalf("folder view missing %q:\n%s", want, folder)
		}
	}
}

func TestExpandHome(t *testing.T) {
	t.Setenv("HOME", filepath.Join(string(filepath.Separator), "home", "user"))
	if got := expandHome("~/fonts"); got != filepath.Join("/home/user", "fonts") {
		t.Fatalf("~/fonts = %q", got)
	}
	if got := expandHome("~"); got != "/home/user" {
		t.Fatalf("~ = %q", got)
	}
	if got := expandHome("/abs/path"); got != "/abs/path" {
		t.Fatalf("absolute path changed: %q", got)
	}
}

func TestProfileFlowImportAppliesFaces(t *testing.T) {
	cfg, dir := testProfileConfig(t)
	faces, err := backup.ScanCache(cfg.CacheDir)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	zipPath, err := backup.Export(cfg.CacheDir, out, faces, "FiraCodeNerdFont-Regular.ttf", "2.3.2", "termux")
	if err != nil {
		t.Fatal(err)
	}

	m := newProfileFlow(flowImport, cfg, "2.3.2", 80, 24)
	if m.step != stepPath {
		t.Fatalf("import should start at the path step, got %v", m.step)
	}
	m.pathInput.SetValue(zipPath)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepPick || len(m.rows) != 2 || len(m.selected) != 2 {
		t.Fatalf("expected 2 pre-selected faces, step=%v rows=%d selected=%d", m.step, len(m.rows), len(m.selected))
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.step != stepConfirm {
		t.Fatalf("expected confirm, got %v", m.step)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(m.importCmd()())
	if m.step != stepResult || !strings.Contains(m.resultTitle, "imported") {
		t.Fatalf("unexpected result: step=%v title=%q detail=%v", m.step, m.resultTitle, m.resultDetail)
	}
	if _, err := os.Stat(cfg.FontDest); err != nil {
		t.Fatalf("font not applied: %v", err)
	}

	// Enter on the result closes the flow back to the menu.
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected a done command")
	}
	app := NewApp(cfg, "2.3.2")
	app.screen = screenProfileFlow
	mm, _ := app.Update(cmd())
	if mm.(AppModel).screen != screenMenu {
		t.Fatalf("done should return to menu, got %v", mm.(AppModel).screen)
	}
}
