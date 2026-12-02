package tui

import (
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func newTestApp() AppModel {
	return NewApp(platform.Config{Platform: platform.Linux, CacheDir: "/nonexistent-cache"}, "2.0.0")
}

// Unit-level checks of the dynamic navigation handler.
func TestNavigatorBackSkipsTransientAndFallsBackToMenu(t *testing.T) {
	app := newTestApp()

	// Nothing to go back to -> main menu.
	app.goBack()
	if app.screen != screenMenu {
		t.Fatalf("goBack with empty history should land on menu, got %d", app.screen)
	}

	app.navigateTo(screenLogs)
	app.navigateTo(screenProcessing) // transient, not recorded
	app.goBack()
	if app.screen != screenLogs {
		t.Fatalf("goBack from transient screen should return to origin, got %d", app.screen)
	}
	app.goBack()
	if app.screen != screenMenu {
		t.Fatalf("goBack should return to main menu, got %d", app.screen)
	}

	// Transient screens are never recorded in history.
	app.navigateTo(screenFetching)
	app.navigateTo(screenInstallSelect)
	app.goBack()
	if app.screen != screenMenu {
		t.Fatalf("transient screenFetching must not be a back target, got %d", app.screen)
	}
}

func TestNavigatorGoHomeClearsHistory(t *testing.T) {
	app := newTestApp()
	app.navigateTo(screenInstallSelect)
	app.navigateTo(screenProcessing)
	app.goHome()
	if app.screen != screenMenu {
		t.Fatalf("goHome should land on menu, got %d", app.screen)
	}
	if len(app.history) != 0 {
		t.Fatalf("goHome should clear history, got %v", app.history)
	}
	app.goBack()
	if app.screen != screenMenu {
		t.Fatalf("back after goHome should stay on menu, got %d", app.screen)
	}
}

func TestNavigatorDoesNotDuplicateHistory(t *testing.T) {
	app := newTestApp()
	app.navigateTo(screenInstallSelect)
	app.navigateTo(screenProcessing)
	app.navigateTo(screenInstallSelect) // revisit same origin from transient
	app.goBack()                        // one pop back to origin...
	app.goBack()                        // ...one pop back to the menu
	if app.screen != screenMenu {
		t.Fatalf("duplicate history entries would break back; got screen %d history %v", app.screen, app.history)
	}
	if len(app.history) != 0 {
		t.Fatalf("history should be empty after popping everything, got %v", app.history)
	}
}

// Integration: the reported bug. Starting a download from font selection and
// cancelling with Esc must return to font selection, not the main menu. The
// same holds for every origin screen (dynamic, not hardcoded).
func TestCancelProcessingReturnsToOriginScreen(t *testing.T) {
	origins := []screen{screenInstallSelect, screenSwitchSelect}
	for _, origin := range origins {
		app := newTestApp()
		app.navigateTo(origin)

		m, _ := app.Update(fontsConfirmedMsg{fonts: []github.FontAsset{{Name: "FiraCode.zip"}}})
		app = m.(AppModel)
		if app.screen != screenProcessing {
			t.Fatalf("origin %d: expected processing screen, got %d", origin, app.screen)
		}

		// Esc cancels processing -> back to the origin screen.
		m, _ = app.Update(backMsg{})
		app = m.(AppModel)
		if app.screen != origin {
			t.Fatalf("origin %d: cancel should return to origin, got %d", origin, app.screen)
		}
	}
}

// Font selection reached through the fetch spinner backs out to the menu,
// not to the transient fetching screen.
func TestFontSelectionBackGoesToMenuNotFetching(t *testing.T) {
	app := newTestApp()

	m, _ := app.Update(menuSelectedMsg{action: ActionInstall})
	app = m.(AppModel)
	if app.screen != screenFetching {
		t.Fatalf("expected fetching screen, got %d", app.screen)
	}

	m, _ = app.Update(fontsFetchedMsg{result: github.FetchResult{Assets: []github.FontAsset{{Name: "FiraCode.zip"}}}})
	app = m.(AppModel)
	if app.screen != screenInstallSelect {
		t.Fatalf("expected install selection, got %d", app.screen)
	}

	m, _ = app.Update(backMsg{})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("Esc on font selection should return to menu, got %d", app.screen)
	}
}

// Cancelling a download inside font selection keeps font selection state, so
// marks/search are not reset.
func TestCancelProcessingKeepsFontSelectionState(t *testing.T) {
	app := newTestApp()
	app.navigateTo(screenInstallSelect)
	app.fontList = newFontListModel("Select Fonts to Install",
		[]github.FontAsset{{Name: "FiraCode.zip"}, {Name: "Hack.zip"}}, true, 80, 24)
	app.fontList.selected["Hack.zip"] = true

	m, _ := app.Update(fontsConfirmedMsg{fonts: []github.FontAsset{{Name: "Hack.zip"}}})
	app = m.(AppModel)
	m, _ = app.Update(backMsg{})
	app = m.(AppModel)

	if app.screen != screenInstallSelect {
		t.Fatalf("expected return to font selection, got %d", app.screen)
	}
	if !app.fontList.selected["Hack.zip"] {
		t.Fatal("font selection state should survive cancel-and-back")
	}
}

func TestFinishProcessingGoesHomeAndIgnoresLateSignals(t *testing.T) {
	app := newTestApp()
	app.navigateTo(screenInstallSelect)
	app.navigateTo(screenProcessing)

	m, _ := app.Update(finishProcessingMsg{})
	app = m.(AppModel)
	if app.screen != screenMenu {
		t.Fatalf("finished processing should go home, got %d", app.screen)
	}
	if len(app.history) != 0 {
		t.Fatalf("finished processing should clear history, got %v", app.history)
	}

	// A cancellation raced with completion: a late finish signal after Esc
	// must not hijack navigation.
	app2 := newTestApp()
	app2.navigateTo(screenInstallSelect)
	app2.navigateTo(screenProcessing)
	m, _ = app2.Update(backMsg{}) // Esc cancels
	app2 = m.(AppModel)
	m, _ = app2.Update(finishProcessingMsg{}) // late signal from the stopped worker
	app2 = m.(AppModel)
	if app2.screen != screenInstallSelect {
		t.Fatalf("late finish signal after cancel must be ignored, got %d", app2.screen)
	}
}
