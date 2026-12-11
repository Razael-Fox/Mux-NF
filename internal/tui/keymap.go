package tui

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// Shared key bindings for every screen. Screens must use these instead of
// hand-rolled msg.String() switches so navigation behaves identically
// everywhere. Vim keys (j/k) are only matched where no text field is
// focused; when a field is focused, j/k are ordinary typing.
var (
	upBinding     = key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑↓/k/j", "navigate"))
	downBinding   = key.NewBinding(key.WithKeys("down", "j"))
	homeBinding   = key.NewBinding(key.WithKeys("home"))
	endBinding    = key.NewBinding(key.WithKeys("end"))
	escBinding    = key.NewBinding(key.WithKeys("esc"))
	enterBinding  = key.NewBinding(key.WithKeys("enter"))
	toggleBinding = key.NewBinding(key.WithKeys("left", "right", "up", "down", "h", "l", "j", "k", "tab"))
)

func isUp(msg tea.KeyMsg) bool    { return key.Matches(msg, upBinding) }
func isDown(msg tea.KeyMsg) bool  { return key.Matches(msg, downBinding) }
func isHome(msg tea.KeyMsg) bool  { return key.Matches(msg, homeBinding) }
func isEnd(msg tea.KeyMsg) bool   { return key.Matches(msg, endBinding) }
func isEsc(msg tea.KeyMsg) bool   { return key.Matches(msg, escBinding) }
func isEnter(msg tea.KeyMsg) bool { return key.Matches(msg, enterBinding) }

// isToggle flips a Yes/No-style choice. It shares the toggleBinding above.
func isToggle(msg tea.KeyMsg) bool { return key.Matches(msg, toggleBinding) }

// renderHelp renders a footer hint, wrapped (never truncated) so no binding
// is ever cut off on a narrow terminal.
func renderHelp(text string, termWidth int) string {
	w := termWidth - 4
	if w < 24 {
		w = 24
	}
	var b strings.Builder
	for i, line := range strings.Split(ansi.Wrap(text, w, " "), "\n") {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("  " + StyleDim.Render(line))
	}
	return b.String()
}

// reducedMotion reports whether animation must stay still: an explicit
// MUX_NF_REDUCED_MOTION=1, or a dumb terminal, disables glow/blink/marquee/
// spinner/blink-cursor ticks.
func reducedMotion() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MUX_NF_REDUCED_MOTION"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return os.Getenv("TERM") == "dumb"
}

// ApplyColorEnv honours NO_COLOR / TERM=dumb by dropping the color profile
// to plain ASCII (text and bold/dim still distinguish states).
func ApplyColorEnv() {
	if _, noColor := os.LookupEnv("NO_COLOR"); noColor || os.Getenv("TERM") == "dumb" {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
}

func blinkCmd() tea.Cmd {
	if reducedMotion() {
		return nil
	}
	return textinput.Blink
}

func spinnerTickCmd(sp spinner.Model) tea.Cmd {
	if reducedMotion() {
		return nil
	}
	return sp.Tick
}
