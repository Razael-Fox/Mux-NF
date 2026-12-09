package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Razael-Fox/Mux-NF/internal/config"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// --- search keybind: search hidden by default, revealed with keybind ---

func TestFontListSearchHiddenByDefaultAndKeybind(t *testing.T) {
	fonts := []github.FontAsset{{Name: "FiraCode.zip"}, {Name: "Hack.zip"}}
	fl := newFontListModel("t", fonts, true, 60, 24)

	if fl.searchActive {
		t.Fatal("search should be hidden by default")
	}
	// Typing while hidden does not filter.
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if len(fl.filtered) != 2 {
		t.Fatalf("typing while search hidden should not filter, got %d", len(fl.filtered))
	}

	// Keybind "/" reveals search; then typing filters normally.
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !fl.searchActive {
		t.Fatal("keybind / should reveal search")
	}
	for _, r := range "fira" {
		fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(fl.filtered) != 1 || fl.filtered[0].Name != "FiraCode.zip" {
		t.Fatalf("typing in shown search should filter, got %+v", fl.filtered)
	}

	// Esc closes search + clears filter (not go back).
	fl, cmd := fl.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if fl.searchActive || len(fl.filtered) != 2 {
		t.Fatalf("Esc should close search and clear filter, active=%v n=%d", fl.searchActive, len(fl.filtered))
	}
	if cmd != nil {
		if _, isBack := cmd().(backMsg); isBack {
			t.Fatal("Esc in search must not trigger back")
		}
	}
}

// --- install-now-or-later: install now or later ---

func TestDecisionKeySendsInstallChoice(t *testing.T) {
	m := newProgressModel(platform.Config{}, []github.FontAsset{{Name: "FiraCode.zip"}}, 80, 24)
	m.decisionCh = make(chan bool, 1)
	m.deciding = true
	m.decisionAsset = "FiraCode.zip"

	// Default cursor = Install Now; Enter confirms.
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if res.deciding {
		t.Fatal("decision should clear after confirm")
	}
	select {
	case v := <-m.decisionCh:
		if !v {
			t.Fatal("Enter on Install Now should send true")
		}
	default:
		t.Fatal("no decision sent")
	}
}

func TestDecisionKeyLaterSendsFalse(t *testing.T) {
	m := newProgressModel(platform.Config{}, []github.FontAsset{{Name: "FiraCode.zip"}}, 80, 24)
	m.decisionCh = make(chan bool, 1)
	m.deciding = true

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // move to Later
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case v := <-m.decisionCh:
		if v {
			t.Fatal("Later should send false")
		}
	default:
		t.Fatal("no decision sent")
	}

	// Y/N shortcuts.
	m.deciding = true
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	select {
	case v := <-m.decisionCh:
		if v {
			t.Fatal("N should send false")
		}
	default:
		t.Fatal("no decision sent for N")
	}
}

func TestDecisionEventBlocksQueue(t *testing.T) {
	m := newProgressModel(platform.Config{}, []github.FontAsset{{Name: "FiraCode.zip"}}, 80, 24)
	m, cmd := m.Update(progressMsg(processEvent{index: 0, state: itemActive, decision: &decisionRequest{asset: "FiraCode.zip"}}))
	if !m.deciding || m.decisionAsset != "FiraCode.zip" {
		t.Fatalf("expected deciding state, got %+v", m)
	}
	if cmd != nil {
		t.Fatal("must not request next event while blocked on decision")
	}
	if !strings.Contains(m.View(), "install it now or later") {
		t.Fatalf("decision view missing prompt:\n%s", m.View())
	}
}

// --- Termux font-file search + search on Termux font-file picker ---

func TestChoiceSearchFiltersAndHandlesNoMatch(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Termux}, []github.FontAsset{{Name: "FiraCode.zip"}}, 80, 24)
	m.choiceCh = make(chan string, 1)
	m.choosing = true
	m.choiceFiles = []installer.FontFile{
		{Entry: "FiraCode-Regular.ttf", Name: "FiraCode-Regular.ttf"},
		{Entry: "FiraCode-Bold.ttf", Name: "FiraCode-Bold.ttf"},
		{Entry: "FiraMono.otf", Name: "FiraMono.otf"},
	}

	// keybind reveals search
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !m.choiceSearchActive {
		t.Fatal("keybind / should reveal choice search")
	}
	for _, r := range "bold" {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(m.filteredChoiceFiles()) != 1 {
		t.Fatalf("expected 1 match, got %d", len(m.filteredChoiceFiles()))
	}

	// Enter applies highlighted match.
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case e := <-m.choiceCh:
		if e != "FiraCode-Bold.ttf" {
			t.Fatalf("expected FiraCode-Bold.ttf, got %q", e)
		}
	default:
		t.Fatal("no choice sent")
	}

	// No match: cannot select + shows handling.
	m.choosing = true
	m.choiceSearchActive = true
	m.choiceSearch.Focus()
	m.choiceSearch.SetValue("zzz-nonexistent")
	if len(m.filteredChoiceFiles()) != 0 {
		t.Fatal("expected no matches")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case e := <-m.choiceCh:
		t.Fatalf("must not select when no match, got %q", e)
	default:
	}
	if !strings.Contains(m.View(), "No matching files found") {
		t.Fatalf("no-match handling missing:\n%s", m.View())
	}
}

// --- batch ordering: batch ordering ---

func TestInstallFlowFlagsPerOrigin(t *testing.T) {
	cfg := platform.Config{Platform: platform.Termux, CacheDir: t.TempDir()}
	app := NewApp(cfg, "2.0.0")

	// Install (multi-select/batch origin)
	app.screen = screenInstallSelect
	m, _ := app.Update(fontsConfirmedMsg{fonts: []github.FontAsset{{Name: "A.zip"}, {Name: "B.zip"}}})
	app = m.(AppModel)
	if !app.progress.askInstallConfirm || !app.progress.askFileChoice {
		t.Fatalf("install flow should set UI#1 + UI#3, got %+v", app.progress)
	}
	app.progress.stop()

	// Switch origin
	app2 := NewApp(cfg, "2.0.0")
	app2.screen = screenSwitchSelect
	m2, _ := app2.Update(fontsConfirmedMsg{fonts: []github.FontAsset{{Name: "A.zip"}}})
	app2 = m2.(AppModel)
	if app2.progress.askInstallConfirm {
		t.Fatal("switch should not ask install-now-later")
	}
	app2.progress.stop()
}

// --- restore profile handler: restore profile handler ---

func TestRestoreProfileHandler(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.json")
	if err := config.Save(cfgFile, config.AppConfig{CachedFonts: []string{"FiraCode.zip", "Hack.zip"}}); err != nil {
		t.Fatal(err)
	}
	cfg := platform.Config{Platform: platform.Termux, CacheDir: filepath.Join(dir, "cache"), ConfigFile: cfgFile, LogFile: filepath.Join(dir, "log.txt")}
	app := NewApp(cfg, "2.0.0")

	m, _ := app.Update(menuSelectedMsg{action: ActionRestore})
	app = m.(AppModel)
	if app.screen != screenRestoreConfirm {
		t.Fatalf("restore should show Restore Profile Menu, got %d", app.screen)
	}

	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	defer app.progress.stop()
	if app.screen != screenProcessing {
		t.Fatalf("confirmed restore should process, got %d", app.screen)
	}
	if app.progress.askFileChoice {
		t.Fatal("restore must NOT ask which ttf/otf (restore profile handler)")
	}
	if app.progress.askInstallConfirm {
		t.Fatal("restore handler should not double-ask per font")
	}
	if len(app.progress.fonts) != 2 {
		t.Fatalf("expected 2 restored fonts, got %d", len(app.progress.fonts))
	}
}

// --- minor corrections: navigation tips use [] ---

func TestNavigationTipsBracketized(t *testing.T) {
	app := NewApp(platform.Config{}, "2.0.0")
	if !strings.Contains(app.View(), "[Enter]") || !strings.Contains(app.View(), "[↑↓]") {
		t.Fatalf("main menu tips missing []:\n%s", app.View())
	}
}

// --- backup remembers the active font ---

func TestBackupProfileRemembersActiveFont(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	termuxDir := filepath.Join(dir, ".termux")
	if err := os.MkdirAll(termuxDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fontBytes := "active font bytes"
	if err := os.WriteFile(filepath.Join(termuxDir, "font.ttf"), []byte(fontBytes), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFontZip(t, filepath.Join(cache, "FiraCode.zip"), map[string]string{
		"FiraCodeNerdFont-Regular.ttf": fontBytes,
	})

	cfg := platform.Config{
		Platform:   platform.Termux,
		CacheDir:   cache,
		FontDest:   filepath.Join(termuxDir, "font.ttf"),
		ConfigFile: filepath.Join(dir, "config.json"),
		LogFile:    filepath.Join(dir, "logs.txt"),
	}

	msg := backupProfileCmd(cfg, []string{"FiraCode.zip"}, true)()
	done, ok := msg.(backupDoneMsg)
	if !ok || done.err != nil || done.active != "FiraCodeNerdFont-Regular.ttf" {
		t.Fatalf("unexpected backup result: %+v", msg)
	}

	conf, err := config.Load(cfg.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if conf.ActiveFont == nil || conf.ActiveFont.Archive != "FiraCode.zip" ||
		conf.ActiveFont.Face != "FiraCodeNerdFont-Regular.ttf" || conf.ActiveFont.Hash == "" {
		t.Fatalf("active font not remembered: %+v", conf.ActiveFont)
	}
	if !conf.VerifyHash {
		t.Fatal("verifyHash should be preserved")
	}
}
