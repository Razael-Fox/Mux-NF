package tui

import (
	"archive/zip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func writeFontZip(t *testing.T, zipPath string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create entry %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("write entry %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
}

func TestRunProcessQueueTermuxAppliesChosenFile(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fontDest := filepath.Join(dir, ".termux", "font.ttf")
	zipPath := filepath.Join(cacheDir, "FiraCode.zip")
	writeFontZip(t, zipPath, map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular-data",
		"FiraCodeNerdFont-Bold.ttf":    "bold-data",
	})

	cfg := platform.Config{
		Platform: platform.Termux,
		CacheDir: cacheDir,
		FontDest: fontDest,
		LogFile:  filepath.Join(dir, "logs.txt"),
	}

	ch := make(chan processEvent, 64)
	choiceCh := make(chan string, 1)
	decisionCh := make(chan bool, 1)
	go runProcessQueue(context.Background(), cfg, []github.FontAsset{{Name: "FiraCode.zip"}}, choiceCh, decisionCh, true, true, nil, ch)

	sawChoice := false
	sawExtract := false
	deadline := time.After(15 * time.Second)

loop:
	for {
		select {
		case ev, ok := <-ch:
			if !ok {
				t.Fatal("queue closed before completion")
			}
			if ev.decision != nil {
				decisionCh <- true // install now
			}
			if ev.choice != nil {
				sawChoice = true
				if len(ev.choice.files) != 2 {
					t.Fatalf("expected 2 font files in choice, got %d", len(ev.choice.files))
				}
				choiceCh <- "FiraCodeNerdFont-Bold.ttf"
			}
			if ev.extracted != "" {
				sawExtract = true
			}
			if ev.allDone {
				break loop
			}
		case <-deadline:
			t.Fatal("timed out waiting for the install queue")
		}
	}

	if !sawChoice {
		t.Fatal("expected a font file choice request on Termux")
	}
	if !sawExtract {
		t.Fatal("expected an extracted-file event")
	}

	got, err := os.ReadFile(fontDest)
	if err != nil {
		t.Fatalf("read installed font: %v", err)
	}
	if string(got) != "bold-data" {
		t.Fatalf("expected the chosen bold file to be applied, got %q", string(got))
	}
}

func TestNeedsFontChoiceOnlyOnTermuxWithMultipleFiles(t *testing.T) {
	one := []installer.FontFile{{Entry: "Font.ttf", Name: "Font.ttf"}}
	many := append(one, installer.FontFile{Entry: "Font-Bold.ttf", Name: "Font-Bold.ttf"})

	if !needsFontChoice(platform.Config{Platform: platform.Termux}, many) {
		t.Fatal("expected Termux with multiple files to request a choice")
	}
	if needsFontChoice(platform.Config{Platform: platform.Termux}, one) {
		t.Fatal("expected single-file Termux archive to skip the choice")
	}
	if needsFontChoice(platform.Config{Platform: platform.Linux}, many) {
		t.Fatal("expected non-Termux platforms to skip the choice")
	}
	if needsFontChoice(platform.Config{Platform: platform.MacOS}, many) {
		t.Fatal("expected non-Termux platforms to skip the choice")
	}
}

func TestProgressChoiceFlowSendsSelectedEntry(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Termux}, []github.FontAsset{
		{Name: "FiraCode.zip"},
	}, 80, 30)
	m.choiceCh = make(chan string, 1)

	files := []installer.FontFile{
		{Entry: "FiraCode-Bold.ttf", Name: "FiraCode-Bold.ttf"},
		{Entry: "FiraCode-Regular.ttf", Name: "FiraCode-Regular.ttf"},
		{Entry: "FiraCode-Light.otf", Name: "FiraCode-Light.otf"},
	}

	m, cmd := m.Update(progressMsg(processEvent{
		index:  0,
		state:  itemActive,
		status: "Waiting for font file selection...",
		choice: &choiceRequest{
			asset:       "FiraCode.zip",
			files:       files,
			recommended: "FiraCode-Regular.ttf",
		},
	}))
	if cmd != nil {
		t.Fatal("expected no command while waiting for a selection")
	}
	if !m.choosing {
		t.Fatal("expected the model to enter choice mode")
	}
	if m.choiceCursor != 1 {
		t.Fatalf("expected the recommended file highlighted, got index %d", m.choiceCursor)
	}

	view := m.View()
	if !strings.Contains(view, "Select Font File to Apply") {
		t.Fatalf("choice view missing title:\n%s", view)
	}
	if !strings.Contains(view, "(recommended)") {
		t.Fatalf("choice view missing recommendation tag:\n%s", view)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.choiceCursor != 2 {
		t.Fatalf("expected cursor 2 after down, got %d", m.choiceCursor)
	}

	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.choosing {
		t.Fatal("expected choice mode to end after Enter")
	}
	if cmd == nil {
		t.Fatal("expected the queue to keep running after a selection")
	}

	select {
	case entry := <-m.choiceCh:
		if entry != "FiraCode-Light.otf" {
			t.Fatalf("expected chosen entry, got %q", entry)
		}
	default:
		t.Fatal("expected the selection to be sent to the queue")
	}
}

func TestProgressChoiceEscapeCancels(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Termux}, []github.FontAsset{
		{Name: "FiraCode.zip"},
	}, 80, 30)
	m.choosing = true
	m.choiceFiles = []installer.FontFile{{Entry: "Font.ttf", Name: "Font.ttf"}}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("expected cancel command")
	}
	if _, ok := cmd().(backMsg); !ok {
		t.Fatalf("expected backMsg, got %#v", cmd())
	}
}

func TestProgressExtractedPanelIsSeparateAndScrolls(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Linux}, []github.FontAsset{
		{Name: "Hack.zip"},
	}, 80, 30)

	names := []string{"Alpha.ttf", "Bravo.ttf", "Charlie.ttf", "Delta.ttf", "Echo.ttf", "Foxtrot.ttf"}
	for _, name := range names {
		m, _ = m.Update(progressMsg(processEvent{
			index:     0,
			state:     itemActive,
			status:    "Extracted " + name,
			extracted: name,
		}))
	}

	view := m.View()
	if !strings.Contains(view, "Extracted Font Files (6)") {
		t.Fatalf("expected extracted files container:\n%s", view)
	}
	if !strings.Contains(view, "╭") || !strings.Contains(view, "╯") {
		t.Fatalf("expected a bordered container:\n%s", view)
	}
	// Height 30 keeps the last 4 entries; older ones have scrolled out.
	if strings.Contains(view, "Alpha.ttf") || strings.Contains(view, "Bravo.ttf") {
		t.Fatalf("expected old entries to scroll out of the panel:\n%s", view)
	}
	for _, name := range []string{"Charlie.ttf", "Delta.ttf", "Echo.ttf", "Foxtrot.ttf"} {
		if !strings.Contains(view, name) {
			t.Fatalf("expected %s in the scrolling panel:\n%s", name, view)
		}
	}
}

func TestProgressExtractedPanelHiddenOnTinyTerminals(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Linux}, []github.FontAsset{
		{Name: "Hack.zip"},
	}, 50, 18)
	m, _ = m.Update(progressMsg(processEvent{index: 0, state: itemActive, extracted: "Hack-Regular.ttf"}))

	if strings.Contains(m.View(), "Extracted Font Files") {
		t.Fatalf("panel should be hidden when the terminal is too short:\n%s", m.View())
	}
}

func TestAppChoiceViewFitsScreen(t *testing.T) {
	cfg := platform.Config{
		Platform:    platform.Termux,
		Arch:        "arm64",
		OSIcon:      "",
		DisplayUser: "Mux-NF",
	}
	app := NewApp(cfg, "2.0.0")
	app.width = 54
	app.height = 24
	app.screen = screenProcessing
	app.progress = newProgressModel(cfg, []github.FontAsset{{Name: "FiraCode.zip"}}, app.width, app.height)

	files := make([]installer.FontFile, 0, 12)
	for i := 0; i < 12; i++ {
		name := fmt.Sprintf("FiraCodeNerdFont-Variant-%02d.ttf", i)
		files = append(files, installer.FontFile{Entry: name, Name: name})
	}
	m, _ := app.progress.Update(progressMsg(processEvent{
		index: 0,
		state: itemActive,
		choice: &choiceRequest{
			asset:       "FiraCode.zip",
			files:       files,
			recommended: files[0].Entry,
		},
	}))
	app.progress = m

	view := app.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 24 {
		t.Fatalf("expected full-screen height 24 lines, got %d", len(lines))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w > 54 {
			t.Fatalf("line %d exceeded 54 columns (got %d): %q", i, w, line)
		}
	}
	if !strings.Contains(view, "Select Font File to Apply") {
		t.Fatalf("expected the picker title in view:\n%s", view)
	}
	if !strings.Contains(view, "[Esc] Cancel") {
		t.Fatalf("expected the footer to stay visible:\n%s", view)
	}
}

func TestAppProcessingWithExtractedPanelFitsScreen(t *testing.T) {
	cfg := platform.Config{
		Platform:    platform.Termux,
		Arch:        "arm64",
		OSIcon:      "",
		DisplayUser: "Mux-NF",
	}
	app := NewApp(cfg, "2.0.0")
	app.width = 54
	app.height = 24
	app.screen = screenProcessing
	app.progress = newProgressModel(cfg, []github.FontAsset{
		{Name: "JetBrainsMono.zip"},
		{Name: "Meslo.zip"},
	}, app.width, app.height)

	for i := 0; i < 5; i++ {
		m, _ := app.progress.Update(progressMsg(processEvent{
			index:     0,
			state:     itemActive,
			extracted: "JetBrainsMonoNerdFont-Regular.ttf",
		}))
		app.progress = m
	}

	view := app.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 24 {
		t.Fatalf("expected full-screen height 24 lines, got %d", len(lines))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w > 54 {
			t.Fatalf("line %d exceeded 54 columns (got %d): %q", i, w, line)
		}
	}
	if !strings.Contains(view, "╮") || !strings.Contains(view, "╯") {
		t.Fatalf("expected intact box borders in narrow terminal view:\n%s", view)
	}
}

func TestRunProcessQueueReappliesActiveFont(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fontDest := filepath.Join(dir, ".termux", "font.ttf")
	zipPath := filepath.Join(cacheDir, "FiraCode.zip")
	writeFontZip(t, zipPath, map[string]string{
		"FiraCodeNerdFont-Regular.ttf": "regular-data",
		"FiraCodeNerdFont-Bold.ttf":    "bold-data",
	})

	cfg := platform.Config{
		Platform: platform.Termux,
		CacheDir: cacheDir,
		FontDest: fontDest,
		LogFile:  filepath.Join(dir, "logs.txt"),
	}

	ch := make(chan processEvent, 64)
	job := &activeFontJob{archive: "FiraCode.zip", face: "FiraCodeNerdFont-Bold.ttf"}
	go runProcessQueue(context.Background(), cfg, []github.FontAsset{{Name: "FiraCode.zip"}}, nil, nil, false, false, job, ch)

	finalStatus := ""
	for ev := range ch {
		if ev.allDone {
			finalStatus = ev.status
		}
	}
	if finalStatus != "Active font re-applied: FiraCodeNerdFont-Bold.ttf" {
		t.Fatalf("unexpected final status: %q", finalStatus)
	}
	got, err := os.ReadFile(fontDest)
	if err != nil {
		t.Fatalf("read applied font: %v", err)
	}
	if string(got) != "bold-data" {
		t.Fatalf("expected the backed-up active face, got %q", string(got))
	}
}

func TestProgressRestoreResultMarquees(t *testing.T) {
	m := newProgressModel(platform.Config{Platform: platform.Termux}, []github.FontAsset{{Name: "JetBrainsMono.zip"}}, 50, 24)
	m.finished = true
	m.holdResult = true
	m.finalStatus = "Checksum mismatch for JetBrainsMono.zip. The backup may be corrupt. Restore skipped it."
	m.finalKind = statusError

	const width = 34
	runes := []rune(m.finalStatus)
	period := len(runes) + marqueeGap
	pause := resultPauseTicks + len(runes)/6
	m.resultAnimating = true

	m.resultFrame = 0
	start, moving := m.marqueeWindow(m.finalStatus, width)
	if !strings.HasPrefix(start, "Checksum mismatch") {
		t.Fatalf("start window should show the beginning, got %q", start)
	}
	if moving {
		t.Fatal("the start pause must not count as moving")
	}

	// Just after the pause the text slides.
	m.resultFrame = pause + 1
	if got, moving := m.marqueeWindow(m.finalStatus, width); !moving || got == start {
		t.Fatalf("expected a moved window, got %q (moving=%v)", got, moving)
	}

	// Near the end, the window already shows the restart behind it.
	m.resultFrame = pause + period - 1
	if got, _ := m.marqueeWindow(m.finalStatus, width); !strings.Contains(got, "Checksum") {
		t.Fatalf("loop should continue into the start, got %q", got)
	}

	// After one full loop it pauses on the start again.
	m.resultFrame = pause + period
	if got, _ := m.marqueeWindow(m.finalStatus, width); got != start {
		t.Fatalf("expected the start after a loop, got %q", got)
	}

	if got, moving := m.marqueeWindow("short", width); got != "short" || moving {
		t.Fatalf("text that fits must not scroll, got %q (moving=%v)", got, moving)
	}

	// No TTY in tests strips styles, so assert the fade keeps the text intact.
	if faded := fadeStatus("abcdef", StyleText, len(fadeSteps)); ansi.Strip(faded) != "abcdef" {
		t.Fatalf("fade must not alter the text, got %q", faded)
	}

	m.resultFrame = 0
	view := m.View()
	if !strings.Contains(view, "Checksum mismatch") || !strings.Contains(view, "[Enter] Continue") {
		t.Fatalf("unexpected view:\n%s", view)
	}
}
