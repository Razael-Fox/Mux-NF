package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestMenuQQuitsAndHomeEndJump(t *testing.T) {
	m := newMenuModel()
	m, cmd := m.Update(keyRunes("q"))
	if cmd == nil {
		t.Fatal("q should emit a command")
	}
	if msg, ok := cmd().(menuSelectedMsg); !ok || msg.action != ActionExit {
		t.Fatalf("q should exit, got %+v", cmd())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if m.cursor != len(m.options)-1 {
		t.Fatalf("End should jump to last, got %d", m.cursor)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyHome})
	if m.cursor != 0 {
		t.Fatalf("Home should jump to first, got %d", m.cursor)
	}
}

func TestFontListVimKeysNavigateUnlessSearching(t *testing.T) {
	fonts := []github.FontAsset{{Name: "A.zip"}, {Name: "B.zip"}, {Name: "C.zip"}}
	fl := newFontListModel("t", fonts, false, 60, 24)
	fl, _ = fl.Update(keyRunes("j"))
	if fl.cursor != 1 {
		t.Fatalf("j should move down, got %d", fl.cursor)
	}
	fl, _ = fl.Update(keyRunes("k"))
	if fl.cursor != 0 {
		t.Fatalf("k should move up, got %d", fl.cursor)
	}
	fl, _ = fl.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if fl.cursor != 2 {
		t.Fatalf("End should jump to last, got %d", fl.cursor)
	}
	// While searching, j types into the filter instead of navigating.
	fl, _ = fl.Update(keyRunes("/"))
	fl, _ = fl.Update(keyRunes("j"))
	if !strings.Contains(fl.search.Value(), "j") {
		t.Fatalf("j should type into active search, got %q", fl.search.Value())
	}
}

func TestDecisionEscMeansLater(t *testing.T) {
	m := newProgressModel(platform.Config{}, []github.FontAsset{{Name: "FiraCode.zip"}}, 80, 24)
	m.decisionCh = make(chan bool, 1)
	m.deciding = true
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.deciding {
		t.Fatal("Esc should resolve the decision")
	}
	select {
	case v := <-m.decisionCh:
		if v {
			t.Fatal("Esc should send false (Later)")
		}
	default:
		t.Fatal("no decision sent")
	}
}

func TestConfirmUpDownToggle(t *testing.T) {
	c := newConfirmModel("Sure?", 60)
	c, _ = c.Update(tea.KeyMsg{Type: tea.KeyDown})
	if !c.yes {
		t.Fatal("Down should toggle to Yes")
	}
	c, _ = c.Update(tea.KeyMsg{Type: tea.KeyUp})
	if c.yes {
		t.Fatal("Up should toggle back to No")
	}
}

func TestReducedMotionStopsTicks(t *testing.T) {
	t.Setenv("MUX_NF_REDUCED_MOTION", "1")
	if !reducedMotion() {
		t.Fatal("env should enable reduced motion")
	}
	if glowTick() != nil || resultTick() != nil || profileMarqueeTick() != nil {
		t.Fatal("ticks must be nil under reduced motion")
	}
	if blinkCmd() != nil {
		t.Fatal("cursor blink must be nil under reduced motion")
	}
}

func TestRenderHelpWrapsWithoutTruncating(t *testing.T) {
	out := renderHelp("[Enter] Apply • [/] Search • [Esc] Cancel", 28)
	for _, want := range []string{"[Enter]", "Apply", "Search", "Cancel", "[Esc]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("wrapped help lost %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "…") {
		t.Fatalf("help must wrap, not truncate:\n%s", out)
	}
	if lines := strings.Split(out, "\n"); len(lines) < 2 {
		t.Fatalf("narrow help should wrap to multiple lines:\n%s", out)
	}
}
