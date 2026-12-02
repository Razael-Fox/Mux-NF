package tui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	// glowTickInterval controls the speed of the status animation.
	glowTickInterval = 90 * time.Millisecond
	// glowTrailWidth is the comet tail length in characters.
	glowTrailWidth = 9
	// glowPauseFrames adds a short pause before the next sweep starts.
	glowPauseFrames = 6
)

// Glow palette (Tokyo Night): dim base, cyan mid-tone, and a near-white peak.
var (
	glowBase = lipgloss.Color("#565f89")
	glowMid  = lipgloss.Color("#7dcfff")
	glowPeak = lipgloss.Color("#e8f4ff")
)

// glowMode selects the motion style of a status animation.
type glowMode int

const (
	// glowSweep is a comet highlight that travels across the text, fading back
	// to the dim base color behind it.
	glowSweep glowMode = iota
	// glowReverseSweep is a comet highlight sweeping right to left.
	glowReverseSweep
	// glowPulse is a synchronized breathing fade of the whole text.
	glowPulse
	// glowBlink is a hard on/off alarm pulse of the whole text.
	glowBlink
)

// statusTheme describes one animation state: a color ramp plus a motion style.
// Base is the dim "faded-out" color, peak is the bright head, and a trailing
// behind the head blends base→mid→peak→base, producing a transparent fade-out.
type statusTheme struct {
	base  lipgloss.Color
	mid   lipgloss.Color
	peak  lipgloss.Color
	trail int
	mode  glowMode
}

// statusThemes assigns a distinct look to every animated status state.
var statusThemes = map[statusKind]statusTheme{
	statusInfo: {
		base: ColorText, mid: ColorText, peak: ColorText, trail: 1, mode: glowPulse,
	},
	statusDownloading: {
		base: glowBase, mid: glowMid, peak: glowPeak, trail: glowTrailWidth, mode: glowSweep,
	},
	// Offline: amber signal-search sweeping right to left, like re-scanning for a network.
	statusOffline: {
		base: "#6b5a36", mid: "#e0af68", peak: "#ffdf9e", trail: 6, mode: glowReverseSweep,
	},
	// Disk full: red alarm blink.
	statusDiskFull: {
		base: "#5a2a33", mid: "#f7768e", peak: "#ffc4cd", trail: 1, mode: glowBlink,
	},
	// Memory overload: slow magenta/purple breathing pulse.
	statusMemory: {
		base: "#4a3a66", mid: "#bb9af7", peak: "#e3d6ff", trail: 1, mode: glowPulse,
	},
	// Generic error: fast red comet sweep left to right with a short tail.
	statusError: {
		base: "#5a2a33", mid: "#f7768e", peak: "#ffc4cd", trail: 5, mode: glowSweep,
	},
}

// pulsePeriodFrames is the breathing cycle length for pulse states.
const pulsePeriodFrames = 24

// blinkPeriodFrames is the full on/off cycle length for alarm states.
const blinkPeriodFrames = 8

// glowTickMsg advances the status animation by one frame.
type glowTickMsg struct{}

func glowTick() tea.Cmd {
	return tea.Tick(glowTickInterval, func(time.Time) tea.Msg {
		return glowTickMsg{}
	})
}

// isDownloadingStatus reports whether the queue is in a download phase.
func isDownloadingStatus(status string) bool {
	return strings.HasPrefix(status, "Downloading")
}

// renderGlowText paints text with a glowing highlight that sweeps from left to
// right. Behind the highlight the color fades back to the dim base, producing a
// transparent fade-out trail as it moves.
func renderGlowText(text string, frame int) string {
	return renderSweep(text, frame, statusThemes[statusDownloading], false)
}

// renderStatusText renders text with the animation matching a status kind.
// Unknown kinds fall back to the downloading comet style.
func renderStatusText(kind statusKind, text string, frame int) string {
	theme, ok := statusThemes[kind]
	if !ok {
		theme = statusThemes[statusDownloading]
	}
	switch theme.mode {
	case glowPulse:
		return renderPulse(text, frame, theme)
	case glowBlink:
		return renderBlink(text, frame, theme)
	case glowReverseSweep:
		return renderSweep(text, frame, theme, true)
	default:
		return renderSweep(text, frame, theme, false)
	}
}

// renderSweep paints text with a comet highlight travelling across it.
func renderSweep(text string, frame int, theme statusTheme, reverse bool) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}
	trail := theme.trail
	if trail < 1 {
		trail = 1
	}

	cycle := len(runes) + trail*2 + glowPauseFrames
	pos := 0
	if cycle > 0 {
		pos = frame % cycle
	}
	head := pos - trail
	if reverse {
		head = len(runes) - 1 - (pos - trail)
	}

	return renderStyled(runes, func(i int) float64 {
		return glowIntensity(i, head, trail)
	}, theme)
}

// renderPulse fades the whole text in and out together.
func renderPulse(text string, frame int, theme statusTheme) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}
	phase := float64(frame%(pulsePeriodFrames+1)) / float64(pulsePeriodFrames)
	// Breathe between 0.25 and 1.0, never fully invisible.
	intensity := 0.25 + 0.75*0.5*(1+math.Cos(2*math.Pi*phase))
	return renderStyled(runes, func(int) float64 { return intensity }, theme)
}

// renderBlink hard-toggles the whole text on/off as an alarm.
func renderBlink(text string, frame int, theme statusTheme) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}
	half := blinkPeriodFrames / 2
	if half < 1 {
		half = 1
	}
	intensity := 0.06
	if (frame%blinkPeriodFrames)/half == 0 {
		intensity = 1.0
	}
	return renderStyled(runes, func(int) float64 { return intensity }, theme)
}

// renderStyled renders each rune with a color interpolated by intensity.
func renderStyled(runes []rune, intensity func(int) float64, theme statusTheme) string {
	var b strings.Builder
	for i, r := range runes {
		b.WriteString(lipgloss.NewStyle().Foreground(statusColor(intensity(i), theme)).Render(string(r)))
	}
	return b.String()
}

// glowIntensity returns 1 at the comet head and fades toward 0 for characters
// behind it. Characters ahead of the head stay at the base color.
func glowIntensity(index, head, trail int) float64 {
	d := head - index
	if d < 0 || d >= trail {
		return 0
	}
	t := 1 - float64(d)/float64(trail)
	return t * t
}

// statusColor interpolates base → mid → peak based on glow intensity.
func statusColor(intensity float64, theme statusTheme) lipgloss.Color {
	switch {
	case intensity <= 0:
		return theme.base
	case intensity >= 1:
		return theme.peak
	case intensity < 0.7:
		return blendHex(theme.base, theme.mid, intensity/0.7)
	default:
		return blendHex(theme.mid, theme.peak, (intensity-0.7)/0.3)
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
