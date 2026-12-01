package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Tokyo Night color palette.
var (
	ColorPrimary   = lipgloss.Color("#7aa2f7")
	ColorSecondary = lipgloss.Color("#7dcfff")
	ColorAccent    = lipgloss.Color("#bb9af7")
	ColorSuccess   = lipgloss.Color("#9ece6a")
	ColorWarning   = lipgloss.Color("#e0af68")
	ColorError     = lipgloss.Color("#f7768e")
	ColorText      = lipgloss.Color("#c0caf5")
	ColorDim       = lipgloss.Color("#565f89")
)

var (
	StyleHeaderBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1)

	StyleTitle = lipgloss.NewStyle().
			Foreground(ColorAccent).
			Bold(true)

	StyleAccent = lipgloss.NewStyle().
			Foreground(ColorAccent).
			Bold(true)

	StyleSubtitle = lipgloss.NewStyle().
			Foreground(ColorWarning).
			Bold(true)

	StylePrimary = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	StyleSecondary = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	StyleText = lipgloss.NewStyle().
			Foreground(ColorText)

	StyleDim = lipgloss.NewStyle().
			Foreground(ColorDim)

	StyleSuccess = lipgloss.NewStyle().
			Foreground(ColorSuccess)

	StyleWarning = lipgloss.NewStyle().
			Foreground(ColorWarning)

	StyleError = lipgloss.NewStyle().
			Foreground(ColorError)

	StyleSearchBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorDim).
			Padding(0, 1)

	StyleLogBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSecondary).
			Padding(0, 1)

	StyleErrorBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorError).
			Padding(0, 1)

	StyleNoteBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorWarning).
			Padding(0, 1)

	// StyleExtractBox is a dedicated container for the scrolling list of
	// extracted font files, kept visually separate from the progress UI.
	StyleExtractBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent).
			Padding(0, 1)
)

// RenderHeader renders a full-width Tokyo Night header bar with dynamic OS icon, user/label, and connectivity status.
func RenderHeader(version, osIcon, displayUser, platformName string, onlineKnown, isOnline bool, termWidth int) string {
	boxWidth := termWidth
	if boxWidth <= 0 {
		boxWidth = 60
	}
	if boxWidth < 34 {
		boxWidth = 34
	}

	if osIcon == "" {
		osIcon = ""
	}
	if displayUser == "" {
		displayUser = "Mux-NF"
	}

	statusStr := StyleDim.Render("checking")
	if onlineKnown {
		if isOnline {
			statusStr = StyleSuccess.Render("online")
		} else {
			statusStr = StyleWarning.Render("offline")
		}
	}

	right := StylePrimary.Render(platformName) +
		StyleDim.Render(" │ ") +
		statusStr

	// StyleHeaderBox has 2 border columns + 2 padding columns = 4 chrome columns.
	// In Lipgloss, Width() sets inner content + padding width (excludes border).
	innerWidth := boxWidth - 4
	rightW := lipgloss.Width(right)
	verStr := "v" + version

	maxLeftW := innerWidth - rightW - 2
	if maxLeftW < 8 {
		maxLeftW = 8
	}

	label := displayUser
	verPart := "  " + verStr
	prefix := osIcon + "  "
	if lipgloss.Width(prefix+label+verPart) > maxLeftW {
		availLabel := maxLeftW - lipgloss.Width(prefix) - lipgloss.Width(verPart)
		if availLabel >= 4 {
			label = ansi.Truncate(label, availLabel, "…")
		} else {
			verPart = ""
			availLabel = maxLeftW - lipgloss.Width(prefix)
			if availLabel > 0 {
				label = ansi.Truncate(label, availLabel, "…")
			}
		}
	}

	left := lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).Render(prefix+label) +
		lipgloss.NewStyle().Foreground(ColorAccent).Render(verPart)

	gap := innerWidth - lipgloss.Width(left) - rightW
	if gap < 1 {
		gap = 1
	}

	content := fmt.Sprintf("%s%s%s", left, strings.Repeat(" ", gap), right)
	return StyleHeaderBox.Width(boxWidth - 2).Render(content)
}

func renderWrappedBox(style lipgloss.Style, text string, termWidth, indent int) string {
	boxWidth := termWidth - (indent * 2)
	if boxWidth < 24 {
		boxWidth = 24
	}
	// Border takes 2 columns; Width() excludes border and includes padding (2 columns).
	styleWidth := boxWidth - 2
	rendered := style.Width(styleWidth).Render(text)
	prefix := strings.Repeat(" ", indent)
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

// renderTitledBox renders pre-formatted multi-line content inside its own
// bordered container, indented to align with the rest of the screen.
func renderTitledBox(style lipgloss.Style, content string, termWidth, indent int) string {
	boxWidth := termWidth - (indent * 2)
	if boxWidth < 24 {
		boxWidth = 24
	}
	rendered := style.Width(boxWidth - 2).Render(content)
	prefix := strings.Repeat(" ", indent)
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}
