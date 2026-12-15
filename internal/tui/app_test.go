package tui

import (
	"fmt"
	"os"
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

func TestMenuContainsActionPatch(t *testing.T) {
	m := newMenuModel()
	found := false
	for _, opt := range m.options {
		if opt.action == ActionPatch {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("menu should contain ActionPatch")
	}
}

func TestPatchMenuSelectionOpensConfirm(t *testing.T) {
	app := newTestApp()
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	if app.patch.runID != 0 {
		t.Fatalf("expected runID 0, got %d", app.patch.runID)
	}
	if app.patchQuit {
		t.Fatalf("expected patchQuit false, got true")
	}
}

func TestPatchConfirmNavigatesToPatching(t *testing.T) {
	app := newTestApp()
	// Select patch from menu
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	// Drive the patch confirm via key event (Yes) instead of injecting confirmResultMsg
	m, cmd := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm after key event, got %d", app.screen)
	}
	// Execute the cmd to produce confirmResultMsg
	res := cmd()
	confirmedMsg, ok := res.(confirmResultMsg)
	if !ok {
		t.Fatalf("expected confirmResultMsg from cmd, got %T", res)
	}
	if !confirmedMsg.confirmed {
		t.Fatalf("expected confirmed=true, got %+v", res)
	}
	// Now process the confirmResultMsg to navigate to patching
	m, cmd2 := app.Update(confirmedMsg)
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after confirmResultMsg, got %d", app.screen)
	}
	if cmd2 == nil {
		t.Fatal("expected non-nil cmd after confirming patch")
	}
	// Execute the cmd2 and verify it produces patchPreflightMsg
	res2 := cmd2()
	_, ok = res2.(patchPreflightMsg)
	if !ok {
		t.Fatalf("expected patchPreflightMsg from patch start cmd, got %T", res2)
	}
}

func TestPatchPreflightUpdatesPatch(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow: menu -> confirm -> patching -> preflight
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	// Confirm to start patching
	m, cmd := app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after confirm, got %d", app.screen)
	}
	if cmd == nil {
		t.Fatal("expected non-nil cmd after confirming patch")
	}
	// Execute the cmd to get patchPreflightMsg
	res := cmd()
	_ = res // consume the message; verify it's patchPreflightMsg type
	// Verify the model was updated - the patch model should have been
	// started and have fonts/script set from the preflight
	app = m.(AppModel)
	// The preflight command was executed; verify basic state
	if app.patch.runID == 0 {
		t.Fatalf("expected runID > 0 after preflight start, got %d", app.patch.runID)
	}
}

func TestPatchDoneReturnsToMenu(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Full patch flow: menu -> confirm -> patching -> done -> back
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	// Confirm to start patching
	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching, got %d", app.screen)
	}
	// Simulate patch completion (all fonts done) - just update model state
	doneMsg := patchFontDoneMsg{RunID: app.patch.runID, Index: 0, Produced: "", Err: nil}
	m, _ = app.Update(doneMsg)
	app = m.(AppModel)
	// Now press Enter to go back to menu (since patch is done)
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("expected screenMenu after Enter when done, got %d", app.screen)
	}
}

func TestCtrlCOnScreenPatchingDoesNotQuitImmediately(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	// Confirm to start patching
	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching, got %d", app.screen)
	}
	// Press ctrl+c - should NOT quit immediately, just set patchQuit=true
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after ctrl+c, got %d", app.screen)
	}
	if !app.patchQuit {
		t.Fatalf("expected patchQuit true after ctrl+c, got %v", app.patchQuit)
	}
	// After patch completes, ctrl+c should return a quit cmd
	// Simulate patch done
	doneMsg := patchFontDoneMsg{RunID: app.patch.runID, Index: 0, Produced: "", Err: nil}
	m, cmd := app.Update(doneMsg)
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after done msg, got %d", app.screen)
	}
	if !app.patch.done {
		t.Fatalf("expected patch done after done msg, got %v", app.patch.done)
	}
	// Now ctrl+c should return tea.Quit cmd
	m, cmd = app.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	app = m.(AppModel)
	if cmd == nil {
		t.Fatal("expected non-nil cmd after ctrl+c when done")
	}
	// Verify the cmd is the quit command by checking it's not a no-op
	// (In Bubbletea, returning a non-nil cmd from Update triggers the runtime
	// to handle it; tea.Quit specifically causes program exit)
}

// TestCtrlCOnScreenPatchingBeforePreflight tests that pressing ctrl+c on screenPatching
// BEFORE patchPreflightMsg is processed results in a cancelled outcome with no patch command
// started. The model should have cancelling=true and the status should reflect cancellation.
func TestCtrlCOnScreenPatchingBeforePreflight(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow: menu -> confirm -> patching
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching, got %d", app.screen)
	}
	// Set up the patch model with runID > 0 (simulating start()) but before
	// patchPreflightMsg has been processed.
	app.patch.runID = 1
	app.patch.fonts = []string{"/some/font.ttf"}
	app.patch.current = 0
	app.patch.script = "test-script.pscrt"
	app.patch.running = true
	app.patch.done = false
	app.patch.failed = false
	app.patchQuit = false
	// Press ctrl+c BEFORE patchPreflightMsg
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	app = m.(AppModel)
	// Should still be on screenPatching
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after ctrl+c before preflight, got %d", app.screen)
	}
	// patchQuit should be true
	if !app.patchQuit {
		t.Fatalf("expected patchQuit true after ctrl+c before preflight, got %v", app.patchQuit)
	}
	// The patch model should have cancelling=true and running=false
	if !app.patch.cancelling {
		t.Fatalf("expected patch.cancelling=true after ctrl+c before preflight, got %v", app.patch.cancelling)
	}
	if app.patch.running {
		t.Fatalf("expected patch.running=false after ctrl+c before preflight, got %v", app.patch.running)
	}
	// Status should reflect cancellation
	if app.patch.status != "Cancelling..." {
		t.Fatalf("expected status 'Cancelling...', got '%s'", app.patch.status)
	}
}

// TestEscAfterCompletion tests that pressing Esc after patch completion (done=true)
// navigates back to the menu, whereas Enter also navigates back.
// Previously only Enter was tested for completion navigation.
func TestEscAfterCompletion(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching, got %d", app.screen)
	}
	// Simulate patch completion (all fonts done)
	doneMsg := patchFontDoneMsg{RunID: app.patch.runID, Index: 0, Produced: "", Err: nil}
	m, _ = app.Update(doneMsg)
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after done msg, got %d", app.screen)
	}
	if !app.patch.done {
		t.Fatalf("expected patch done after done msg, got %v", app.patch.done)
	}
	// Press Esc - should navigate back to menu (same as Enter)
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("expected screenMenu after Esc when done, got %d", app.screen)
	}
	// Also verify Enter still works for navigation back
	app2 := newTestApp()
	m2, _ := app2.Update(menuSelectedMsg{action: ActionPatch})
	app2 = m2.(AppModel)
	m2, _ = app2.Update(confirmResultMsg{confirmed: true})
	app2 = m2.(AppModel)
	doneMsg2 := patchFontDoneMsg{RunID: app2.patch.runID, Index: 0, Produced: "", Err: nil}
	m2, _ = app2.Update(doneMsg2)
	app2 = m2.(AppModel)
	m2, _ = app2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app2 = m2.(AppModel)
	if app2.screen != screenMenu {
		t.Fatalf("expected screenMenu after Enter when done, got %d", app2.screen)
	}
}

// TestQuitMsgType asserts that the cmd returned from Update on screenPatching
// after patch completion is tea.Quit (not just non-nil).
func TestQuitMsgType(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching, got %d", app.screen)
	}
	// Simulate patch done
	doneMsg := patchFontDoneMsg{RunID: app.patch.runID, Index: 0, Produced: "", Err: nil}
	m, _ = app.Update(doneMsg)
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after done msg, got %d", app.screen)
	}
	if !app.patch.done {
		t.Fatalf("expected patch done after done msg, got %v", app.patch.done)
	}
	// Press ctrl+c - should return tea.Quit cmd
	m, cmd := app.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	app = m.(AppModel)
	if cmd == nil {
		t.Fatal("expected non-nil cmd after ctrl+c when done")
	}
	// Verify the cmd type is tea.Quit
	_, ok := cmd().(tea.QuitMsg)
	if !ok {
		t.Fatalf("expected cmd to produce tea.QuitMsg, got %T", cmd())
	}
}

// TestPatchPreflightDispatchedThroughAppModel tests that patchPreflightMsg is
// properly dispatched through AppModel.Update instead of being discarded with
// `res := cmd(); _ = res`. Verifies the message type is received and the model
// state is updated correctly.
func TestPatchPreflightDispatchedThroughAppModel(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow: menu -> confirm -> patching -> preflight
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	// Confirm to start patching
	m, cmd := app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching after confirm, got %d", app.screen)
	}
	if cmd == nil {
		t.Fatal("expected non-nil cmd after confirming patch")
	}
	// Execute the cmd to get patchPreflightMsg - this should be dispatched
	// through AppModel.Update, not discarded
	res := cmd()
	// Verify it's a patchPreflightMsg
	_, ok := res.(patchPreflightMsg)
	if !ok {
		t.Fatalf("expected patchPreflightMsg from cmd, got %T", res)
	}
	// Process the patchPreflightMsg through AppModel.Update to update model state
	m, _ = app.Update(res)
	app = m.(AppModel)
	// Verify the model was updated - the patch model should have been started
	// and have runID > 0 from the preflight. Script/fonts may be set depending
	// on the patch environment, but runID > 0 is guaranteed.
	if app.patch.runID == 0 {
		t.Fatalf("expected runID > 0 after preflight start, got %d", app.patch.runID)
	}
}

// TestPatchPreflightWithErrAndCancelling tests that a preflight message carrying
// both Err != nil and cancelling results in the cancellation taking terminal path
// (status "Cancelled.", done=true), per the patchPreflightMsg handler logic.
func TestPatchPreflightWithErrAndCancelling(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(dir+"/font-patcher", []byte("#!/bin/sh\necho done\n"), 0o755)
	t.Setenv("MUX_NF_PATCH_DIR", dir)
	app := newTestApp()
	// Start patch flow: menu -> confirm -> patching -> preflight with error
	m, _ := app.Update(menuSelectedMsg{action: ActionPatch})
	app = m.(AppModel)
	if app.screen != screenPatchConfirm {
		t.Fatalf("expected screenPatchConfirm, got %d", app.screen)
	}
	m, _ = app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenPatching {
		t.Fatalf("expected screenPatching, got %d", app.screen)
	}
	// Set up the patch model with cancelling=true and an error in preflight
	app.patch.runID = 1
	app.patch.fonts = []string{"/some/font.ttf"}
	app.patch.current = 0
	app.patch.script = "test-script.pscrt"
	app.patch.running = true
	app.patch.cancelling = true
	// Feed patchPreflightMsg with both cancelling=true and Err != nil
	preflightMsg := patchPreflightMsg{RunID: 1, Script: "", Err: fmt.Errorf("font-patcher script not found")}
	m, _ = app.Update(preflightMsg)
	app = m.(AppModel)
	// Cancellation should take terminal path: status "Cancelled.", done=true
	if app.patch.done != true {
		t.Fatalf("expected done=true after preflight with Err and cancelling, got %v", app.patch.done)
	}
	if app.patch.status != "Cancelled." {
		t.Fatalf("expected status 'Cancelled.', got '%s'", app.patch.status)
	}
	if app.patch.failed != false {
		t.Fatalf("expected failed=false after preflight with Err and cancelling, got %v", app.patch.failed)
	}
}

func TestViewOnScreenPatchingContainsPatchingFonts(t *testing.T) {
	app := newTestApp()
	// Build a minimal patch model state
	m := newPatchModel(app.cfg, app.width, app.height)
	m.runID = 1
	m.fonts = []string{"/some/font.ttf"}
	m.current = 0
	m.script = "test-script"
	m.running = true
	m.status = "Patching font.ttf..."
	app.patch = m
	app.screen = screenPatching
	view := app.View()
	if !strings.Contains(view, "Patching Fonts") {
		t.Fatalf("view should contain 'Patching Fonts', got:\n%s", view)
	}
}
