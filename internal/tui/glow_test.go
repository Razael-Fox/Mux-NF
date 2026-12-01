package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func TestRenderGlowTextPreservesPlainText(t *testing.T) {
	text := "Downloading..."
	for _, frame := range []int{0, 5, 12, 30, 60, 200, 2000} {
		if got := ansi.Strip(renderGlowText(text, frame)); got != text {
			t.Fatalf("frame %d changed the text: %q", frame, got)
		}
	}
	if got := renderGlowText("", 3); got != "" {
		t.Fatalf("expected empty output for empty text, got %q", got)
	}
}

func TestGlowIntensityFadesBehindHead(t *testing.T) {
	head := 8
	if got := glowIntensity(head, head); got != 1 {
		t.Fatalf("expected full intensity at the head, got %v", got)
	}
	if got := glowIntensity(head+1, head); got != 0 {
		t.Fatalf("expected no glow ahead of the head, got %v", got)
	}
	if got := glowIntensity(head-glowTrailWidth, head); got != 0 {
		t.Fatalf("expected the trail to end after %d chars, got %v", glowTrailWidth, got)
	}

	prev := 1.0
	for i := head - 1; i > head-glowTrailWidth; i-- {
		v := glowIntensity(i, head)
		if v >= prev {
			t.Fatalf("expected intensity to fade behind the head at index %d: %v >= %v", i, v, prev)
		}
		prev = v
	}
}

func TestGlowColorRamp(t *testing.T) {
	if glowColor(0) != glowBase {
		t.Fatalf("expected base color at 0, got %s", glowColor(0))
	}
	if glowColor(1) != glowPeak {
		t.Fatalf("expected peak color at 1, got %s", glowColor(1))
	}
	if glowColor(0.7) != glowMid {
		t.Fatalf("expected mid color at 0.7, got %s", glowColor(0.7))
	}
	if glowColor(0.3) == glowBase || glowColor(0.3) == glowMid {
		t.Fatalf("expected an interpolated color at 0.3, got %s", glowColor(0.3))
	}
}

func TestProgressDownloadingGlowLifecycle(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Linux}, []github.FontAsset{
		{Name: "Hack.zip"},
	}, 80, 24)

	var cmd tea.Cmd
	m, cmd = m.Update(progressMsg(processEvent{
		index:    0,
		state:    itemActive,
		status:   "Downloading...",
		progress: 0.2,
	}))
	if !m.glowActive {
		t.Fatal("expected the glow animation to start while downloading")
	}
	if cmd == nil {
		t.Fatal("expected the glow tick to be scheduled")
	}

	before := m.glowFrame
	m, cmd = m.Update(glowTickMsg{})
	if !m.glowActive || m.glowFrame != before+1 {
		t.Fatalf("expected the frame to advance, got active=%v frame=%d", m.glowActive, m.glowFrame)
	}
	if cmd == nil {
		t.Fatal("expected the glow tick to keep running while downloading")
	}

	m, _ = m.Update(progressMsg(processEvent{
		index:    0,
		state:    itemActive,
		status:   "Extracting & installing...",
		progress: 1,
	}))
	if m.glowActive {
		t.Fatal("expected the glow animation to stop outside the download phase")
	}
	if _, cmd = m.Update(glowTickMsg{}); cmd != nil {
		t.Fatal("expected the glow tick chain to stop")
	}
}

func TestProgressViewShowsDownloadingStatus(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Linux}, []github.FontAsset{
		{Name: "Hack.zip"},
	}, 80, 24)
	m, _ = m.Update(progressMsg(processEvent{
		index:    0,
		state:    itemActive,
		status:   "Downloading...",
		progress: 0.35,
	}))

	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Downloading...") {
		t.Fatalf("expected the downloading status in view:\n%s", view)
	}
}
