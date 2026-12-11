package tui

import (
	"strings"
	"testing"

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

var errTestUpdate = testError("boom")

type testError string

func (e testError) Error() string { return string(e) }
