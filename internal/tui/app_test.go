package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func TestMenuNavigationAndSelection(t *testing.T) {
	m := newMenuModel()
	if m.cursor != 0 {
		t.Fatalf("expected initial cursor 0, got %d", m.cursor)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Fatalf("expected cursor 1 after down, got %d", m.cursor)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != len(m.options)-1 {
		t.Fatalf("expected wrap-around to %d, got %d", len(m.options)-1, m.cursor)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected non-nil cmd on Enter")
	}
	msg := cmd()
	sel, ok := msg.(menuSelectedMsg)
	if !ok || sel.action != ActionExit {
		t.Fatalf("expected ActionExit, got %#v", msg)
	}
}

func TestFontListFilterAndMultiSelect(t *testing.T) {
	fonts := []github.FontAsset{
		{Name: "FiraCode.zip", IsCached: true},
		{Name: "Hack.zip", IsCached: false},
		{Name: "JetBrainsMono.zip", IsCached: false},
	}

	fl := newFontListModel("Select Fonts", fonts, true, 60, 30)

	// Reveal search (keybind "/"), then type "fira"
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "fira" {
		fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(fl.filtered) != 1 || fl.filtered[0].Name != "FiraCode.zip" {
		t.Fatalf("expected 1 filtered font FiraCode.zip, got %+v", fl.filtered)
	}

	// Toggle with space
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeySpace})
	if !fl.selected["FiraCode.zip"] {
		t.Fatal("expected FiraCode.zip to be selected")
	}

	// Confirm with enter
	_, cmd := fl.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected non-nil confirm cmd")
	}
	res, ok := cmd().(fontsConfirmedMsg)
	if !ok || len(res.fonts) != 1 || res.fonts[0].Name != "FiraCode.zip" {
		t.Fatalf("unexpected confirmed fonts: %#v", res)
	}
}

func TestFontListEnterInstallsHighlightedFontWithoutSelection(t *testing.T) {
	fonts := []github.FontAsset{
		{Name: "FiraCode.zip"},
		{Name: "Hack.zip"},
	}

	fl := newFontListModel("Select Fonts to Install", fonts, true, 60, 30)
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "fira" {
		fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(fl.filtered) != 1 {
		t.Fatalf("expected 1 filtered font, got %d", len(fl.filtered))
	}

	// Enter without Space must install the highlighted font instead of going back.
	_, cmd := fl.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected Enter to confirm the highlighted font")
	}
	res, ok := cmd().(fontsConfirmedMsg)
	if !ok || len(res.fonts) != 1 || res.fonts[0].Name != "FiraCode.zip" {
		t.Fatalf("expected single FiraCode.zip install, got %#v", res)
	}
}

func TestFontListEnterWithNoMatchesIsNoOp(t *testing.T) {
	fonts := []github.FontAsset{{Name: "FiraCode.zip"}}
	fl := newFontListModel("Select Fonts to Install", fonts, true, 60, 30)
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "zzz" {
		fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(fl.filtered) != 0 {
		t.Fatalf("expected no matches, got %d", len(fl.filtered))
	}

	_, cmd := fl.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatalf("expected no confirmation with an empty result list, got %#v", cmd())
	}
}

func TestFontListEnterInstallsAllMarkedFonts(t *testing.T) {
	fonts := []github.FontAsset{
		{Name: "Hack.zip"},
		{Name: "FiraCode.zip"},
	}
	fl := newFontListModel("Select Fonts to Install", fonts, true, 60, 30)

	// Mark both fonts with Space.
	for _, r := range "zip" {
		fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeySpace})
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyDown})
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeySpace})

	_, cmd := fl.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected Enter to confirm the marked fonts")
	}
	res, ok := cmd().(fontsConfirmedMsg)
	if !ok || len(res.fonts) != 2 {
		t.Fatalf("expected 2 confirmed fonts, got %#v", res)
	}
}

func TestAppRenderHeaderAndDynamicOnlineStatus(t *testing.T) {
	cfgTermux := platform.Config{
		Platform:    platform.Termux,
		Arch:        "arm64",
		OSIcon:      "",
		DisplayUser: "Mux-NF",
	}
	app := NewApp(cfgTermux, "2.0.0")
	view := app.View()
	if !strings.Contains(view, "") || !strings.Contains(view, "Mux-NF") || !strings.Contains(view, "v2.0.0") || !strings.Contains(view, "Termux") {
		t.Fatalf("Termux header missing expected fields in view:\n%s", view)
	}
	if !strings.Contains(view, "Install New Fonts") {
		t.Fatalf("menu missing Install New Fonts in view:\n%s", view)
	}

	// Simulate dynamic online -> offline -> online updates inside TUI
	m, _ := app.Update(onlineStatusMsg{online: true})
	app = m.(AppModel)
	if !strings.Contains(app.View(), "online") {
		t.Fatalf("expected online status in header:\n%s", app.View())
	}

	m, cmd := app.Update(onlineTickMsg{})
	app = m.(AppModel)
	if !app.checkingOnline || cmd == nil {
		t.Fatal("expected onlineTickMsg to schedule background online check")
	}

	m, _ = app.Update(onlineStatusMsg{online: false})
	app = m.(AppModel)
	if !strings.Contains(app.View(), "offline") {
		t.Fatalf("expected offline status in header after update:\n%s", app.View())
	}

	// Desktop header uses OS icon and desktop user
	cfgDesktop := platform.Config{
		Platform:    platform.Linux,
		Arch:        "amd64",
		OSIcon:      "",
		DisplayUser: "razel",
	}
	desktopApp := NewApp(cfgDesktop, "2.0.0")
	desktopView := desktopApp.View()
	if !strings.Contains(desktopView, "") || !strings.Contains(desktopView, "razel") || !strings.Contains(desktopView, "Linux") {
		t.Fatalf("Desktop header missing expected OS icon/user in view:\n%s", desktopView)
	}
}

func TestFullScreenLayoutRespectsColumnsAndHeight(t *testing.T) {
	t.Setenv("COLUMNS", "54")
	t.Setenv("HEIGHT", "24")

	cfg := platform.Config{
		Platform:    platform.Termux,
		Arch:        "arm64",
		OSIcon:      "",
		DisplayUser: "Mux-NF",
	}
	app := NewApp(cfg, "2.0.0")
	if app.width != 54 || app.height != 24 {
		t.Fatalf("expected initial size 54x24 from env, got %dx%d", app.width, app.height)
	}

	// Check processing screen with multi-font Termux note box does not clip or exceed 54x24
	app.screen = screenProcessing
	app.progress = newProgressModel(cfg, []github.FontAsset{
		{Name: "JetBrainsMono.zip"},
		{Name: "Meslo.zip"},
	}, app.width, app.height)

	view := app.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 24 {
		t.Fatalf("expected full-screen height 24 lines, got %d", len(lines))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w > 54 {
			t.Fatalf("line %d exceeded 54 columns (got %d): %q", i, w, line)
		}
	}
	if !strings.Contains(view, "╮") || !strings.Contains(view, "╯") {
		t.Fatalf("expected intact box borders in narrow terminal view:\n%s", view)
	}
}
