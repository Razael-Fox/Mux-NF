package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	// glowTickInterval controls the sweep speed of the downloading animation.
	glowTickInterval = 90 * time.Millisecond
	// glowTrailWidth is the comet tail length in characters.
	glowTrailWidth = 9
	// glowPauseFrames adds a short pause before the next sweep starts.
	glowPauseFrames = 6
)

// Glow palette: dim base, cyan mid-tone, and a near-white peak.
var (
	glowBase = lipgloss.Color("#565f89")
	glowMid  = lipgloss.Color("#7dcfff")
	glowPeak = lipgloss.Color("#e8f4ff")
)

// glowTickMsg advances the downloading text animation by one frame.
type glowTickMsg struct{}

func glowTick() tea.Cmd {
	return tea.Tick(glowTickInterval, func(time.Time) tea.Msg {
		return glowTickMsg{}
	})
}

// isDownloadingStatus reports whether the queue is in a download phase, which
// is when the glowing status text animates.
func isDownloadingStatus(status string) bool {
	return strings.HasPrefix(status, "Downloading")
}

// renderGlowText paints text with a glowing highlight that sweeps from left to
// right. Behind the highlight the color fades back to the dim base, producing a
// transparent fade-out trail as it moves.
func renderGlowText(text string, frame int) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}

	cycle := len(runes) + glowTrailWidth*2 + glowPauseFrames
	pos := 0
	if cycle > 0 {
		pos = frame % cycle
	}
	head := pos - glowTrailWidth

	var b strings.Builder
	for i, r := range runes {
		intensity := glowIntensity(i, head)
		b.WriteString(lipgloss.NewStyle().Foreground(glowColor(intensity)).Render(string(r)))
	}
	return b.String()
}

// glowIntensity returns 1 at the comet head and fades toward 0 for characters
// behind it. Characters ahead of the head stay at the base color.
func glowIntensity(index, head int) float64 {
	d := head - index
	if d < 0 || d >= glowTrailWidth {
		return 0
	}
	t := 1 - float64(d)/float64(glowTrailWidth)
	return t * t
}

// glowColor interpolates dim → cyan → near-white based on the glow intensity.
func glowColor(intensity float64) lipgloss.Color {
	switch {
	case intensity <= 0:
		return glowBase
	case intensity >= 1:
		return glowPeak
	case intensity < 0.7:
		return blendHex(glowBase, glowMid, intensity/0.7)
	default:
		return blendHex(glowMid, glowPeak, (intensity-0.7)/0.3)
	}
}

func blendHex(from, to lipgloss.Color, t float64) lipgloss.Color {
	fr, fg, fb := parseHexColor(string(from))
	tr, tg, tb := parseHexColor(string(to))
	mix := func(a, b int) int {
		return int(float64(a) + (float64(b)-float64(a))*t + 0.5)
	}
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", mix(fr, tr), mix(fg, tg), mix(fb, tb)))
}

func parseHexColor(s string) (int, int, int) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return 0, 0, 0
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff
}
