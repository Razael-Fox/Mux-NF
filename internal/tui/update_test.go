package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/Razael-Fox/Mux-NF/internal/updater"
)

func TestAutomaticUpdateCheckShowsFooterHint(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")

	m, _ := app.Update(updateCheckMsg{result: updater.Result{Current: "2.2.0", Latest: "v2.3.0"}})
	app = m.(AppModel)
	if !strings.Contains(app.updateHint, "v2.3.0") {
		t.Fatalf("expected update hint, got %q", app.updateHint)
	}
	if app.updateHintIcon != "↑" {
		t.Fatalf("expected the up-arrow icon for an available update, got %q", app.updateHintIcon)
	}
	if app.statusBanner != "" {
		t.Fatalf("update should not use the prominent banner, got %q", app.statusBanner)
	}
	if app.screen != screenMenu {
		t.Fatalf("automatic check changed the screen to %v", app.screen)
	}
}

func TestAutomaticUpdateCheckIsSilentWhenCurrent(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")

	m, _ := app.Update(updateCheckMsg{result: updater.Result{Current: "2.2.0", Latest: "v2.2.0"}})
	app = m.(AppModel)
	if app.statusBanner != "" || app.errorBanner != "" {
		t.Fatalf("expected silence, got banner=%q error=%q", app.statusBanner, app.errorBanner)
	}
}

func TestManualUpdateCheckAsksForConfirmation(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.screen = screenUpdating // as after ActionUpdate navigates there

	m, _ := app.Update(updateCheckMsg{manual: true, result: updater.Result{Current: "2.2.0", Latest: "v2.3.0"}})
	app = m.(AppModel)
	if app.screen != screenUpdateConfirm {
		t.Fatalf("expected confirmation screen, got %v", app.screen)
	}
	if app.pendingUpdate == nil || app.pendingUpdate.Latest != "v2.3.0" {
		t.Fatalf("expected pending update, got %+v", app.pendingUpdate)
	}
}

func TestManualUpdateCheckWhenCurrent(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.screen = screenUpdating // as after ActionUpdate navigates there

	m, _ := app.Update(updateCheckMsg{manual: true, result: updater.Result{Current: "2.2.0", Latest: "v2.2.0"}})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("expected to return to the menu, got %v", app.screen)
	}
	if !strings.Contains(app.updateHint, "up to date") {
		t.Fatalf("expected an up-to-date hint, got %q", app.updateHint)
	}
	if app.updateHintIcon != "✓" {
		t.Fatalf("expected the check icon when already up to date, got %q", app.updateHintIcon)
	}
}

func TestManualUpdateCheckError(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.screen = screenUpdating // as after ActionUpdate navigates there

	m, _ := app.Update(updateCheckMsg{manual: true, err: errTestUpdate})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("expected to return to the menu, got %v", app.screen)
	}
	if !strings.Contains(app.errorBanner, "Update check failed") {
		t.Fatalf("expected an error banner, got %q", app.errorBanner)
	}
}

func TestUpdateDoneReportsResult(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")

	m, _ := app.Update(updateDoneMsg{version: "v2.3.0"})
	app = m.(AppModel)
	if app.screen != screenMenu || !strings.Contains(app.updateHint, "v2.3.0") {
		t.Fatalf("screen=%v hint=%q", app.screen, app.updateHint)
	}
	if app.updateHintIcon != "✓" {
		t.Fatalf("expected the check icon after a successful update, got %q", app.updateHintIcon)
	}

	m, _ = app.Update(updateDoneMsg{err: errTestUpdate})
	app = m.(AppModel)
	if !strings.Contains(app.errorBanner, "Update failed") {
		t.Fatalf("expected an update error banner, got %q", app.errorBanner)
	}
}

// Regression: screenUpdateConfirm must forward keys to the confirm model;
// without it arrow/Esc/Enter were dead and the dialog hung.
func TestUpdateConfirmForwardsKeys(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.screen = screenUpdating // as after ActionUpdate navigates there
	m, _ := app.Update(updateCheckMsg{manual: true, result: updater.Result{Current: "2.2.0", Latest: "v2.3.0"}})
	app = m.(AppModel)
	if app.screen != screenUpdateConfirm {
		t.Fatalf("expected confirmation screen, got %v", app.screen)
	}

	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyRight})
	app = m.(AppModel)
	if !app.confirm.yes {
		t.Fatal("arrow key did not toggle the confirm choice")
	}

	m, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = m.(AppModel)
	if cmd == nil {
		t.Fatal("Esc on update confirmation produced no command")
	}
	if _, ok := cmd().(confirmResultMsg); !ok {
		t.Fatalf("Esc should emit confirmResultMsg, got %T", cmd())
	}
	if app.screen != screenUpdateConfirm {
		t.Fatalf("Esc should stay until confirmResultMsg is handled, got %v", app.screen)
	}

	m, _ = app.Update(confirmResultMsg{confirmed: false})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("declining update should return to menu, got %v", app.screen)
	}
}

var errTestUpdate = testError("boom")

type testError string

func (e testError) Error() string { return string(e) }

// Stale/duplicate confirm results must not fall through to cache-clear.
func TestStaleConfirmResultIgnored(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.screen = screenUpdating
	app.updating = true
	m, cmd := app.Update(confirmResultMsg{confirmed: true})
	app = m.(AppModel)
	if app.screen != screenUpdating {
		t.Fatalf("stale confirm changed screen to %v (cache-clear fallthrough?)", app.screen)
	}
	if cmd != nil {
		t.Fatal("stale confirm should produce no command")
	}
}

// Duplicate fontsConfirmedMsg after processing started must be ignored.
func TestDuplicateFontsConfirmedIgnored(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.screen = screenProcessing
	m, cmd := app.Update(fontsConfirmedMsg{fonts: []github.FontAsset{{Name: "X.zip"}}})
	app = m.(AppModel)
	if app.screen != screenProcessing || cmd != nil {
		t.Fatalf("duplicate confirm hijacked processing: screen=%v cmd=%v", app.screen, cmd)
	}
}

// Esc cancels the spinner screens while a check/fetch is in flight.
func TestEscCancelsFetching(t *testing.T) {
	app := NewApp(platform.Config{Platform: platform.Linux}, "2.2.0")
	app.navigateTo(screenFetching)
	m, _ := app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("Esc on fetching should return to menu, got %v", app.screen)
	}
	// Late fetch result must not hijack navigation back.
	m, _ = app.Update(fontsFetchedMsg{result: github.FetchResult{Assets: []github.FontAsset{{Name: "X.zip"}}}})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("stale fetch result hijacked screen to %v", app.screen)
	}
}
