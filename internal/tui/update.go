package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/Razael-Fox/Mux-NF/internal/updater"
)

// updateCheckMsg carries the result of an update check, manual (menu) or
// automatic (once per day on startup).
type updateCheckMsg struct {
	result updater.Result
	err    error
	manual bool
}

// updateDoneMsg reports the outcome of downloading and replacing the binary.
type updateDoneMsg struct {
	version string
	err     error
}

func checkUpdateCmd(cfg platform.Config, current string, manual bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := updater.Check(ctx, cfg, current)
		return updateCheckMsg{result: res, err: err, manual: manual}
	}
}

func applyUpdateCmd(res updater.Result) tea.Cmd {
	return func() tea.Msg {
		exe, err := updater.SelfPath()
		if err != nil {
			return updateDoneMsg{err: err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if err := updater.Apply(ctx, res.Asset, exe, nil); err != nil {
			return updateDoneMsg{err: err}
		}
		return updateDoneMsg{version: res.Latest}
	}
}

func (m AppModel) updateView() string {
	label := m.updateStatus
	if label == "" {
		label = "Checking for updates..."
	}
	return fmt.Sprintf("  %s  %s", m.spinner.View(), StyleText.Render(label))
}

// updateFooterView renders the small, non-blocking update hint at the bottom of
// the menu. An empty hint renders nothing.
func (m AppModel) updateFooterView() string {
	if m.updateHint == "" {
		return ""
	}
	icon := m.updateHintIcon
	if icon == "" {
		icon = "↑"
	}
	return footerNotice(icon, m.updateHint)
}

// footerNotice is a quiet one-line notice: an icon plus readable text, never
// color alone. The icon picks the tone: success for a completed/no-op state,
// warning for something available.
func footerNotice(icon, text string) string {
	style := StyleWarning
	if icon == "✓" {
		style = StyleSuccess
	}
	return "\n  " + style.Render(icon+" ") + StyleText.Render(text)
}

// debugUpdateNotice renders a preview of the update notification for UI
// debugging, without waiting for a real release. It is inert unless
// MUX_NF_DEBUG_UPDATE is set (any value; "1" shows a placeholder version).
//
// DEBUG ONLY: comment out or delete its single call in AppModel.View (and this
// function) to remove the feature entirely.
func debugUpdateNotice() string {
	v := strings.TrimSpace(os.Getenv("MUX_NF_DEBUG_UPDATE"))
	if v == "" {
		return ""
	}
	if v == "1" {
		v = "v9.9.9"
	}
	return footerNotice("↑", "Update available: "+v+" (debug)")
}
