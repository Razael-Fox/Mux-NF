package tui

// navigation.go implements a dynamic screen-navigation handler shared by every
// screen. Child models never hardcode where "back" or "cancel" goes; they emit
// a message and the root app routes it through this handler. A screen-history
// stack tracks where each screen was opened from, so Esc on a nested screen
// (e.g. cancelling a download started from font selection) returns to the
// screen that opened it instead of always jumping to the main menu. The same
// handler applies uniformly to every page; transient/loading screens are never
// kept in history and are skipped when going back.

// backMsg asks to go back one level (Esc / cancel). The destination is decided
// by the navigation handler from the screen-history stack, never hardcoded.
type backMsg struct{}

// transient reports whether a screen is a transient state (loading spinner,
// processing view, confirmation overlay). Transient screens are never recorded
// in history and are skipped when popping back.
func (s screen) transient() bool {
	switch s {
	case screenFetching, screenClearing, screenProcessing, screenClearConfirm, screenRestoreConfirm, screenUpdateConfirm, screenUpdating,
		screenRemoveConfirm, screenRemoving:
		return true
	default:
		return false
	}
}

// navigateTo switches to `to`, recording the current screen on the history
// stack so goBack can return to it. Transient screens are never recorded.
func (m *AppModel) navigateTo(to screen) {
	if m.screen != to && !m.screen.transient() {
		if len(m.history) == 0 || m.history[len(m.history)-1] != m.screen {
			m.history = append(m.history, m.screen)
		}
	}
	m.screen = to
}

// goBack pops history, skipping transient screens, and returns to the most
// recent origin screen. Falls back to the main menu when there is nothing to
// go back to. Any running process on the current screen is stopped first.
func (m *AppModel) goBack() {
	if m.screen == screenProcessing {
		m.progress.stop()
	}
	for len(m.history) > 0 {
		prev := m.history[len(m.history)-1]
		m.history = m.history[:len(m.history)-1]
		if prev.transient() {
			continue
		}
		m.screen = prev
		return
	}
	m.screen = screenMenu
}

// goHome returns to the main menu and clears the navigation history.
func (m *AppModel) goHome() {
	if m.screen == screenProcessing {
		m.progress.stop()
	}
	m.history = nil
	m.screen = screenMenu
}
