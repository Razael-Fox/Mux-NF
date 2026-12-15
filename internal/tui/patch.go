package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/patcher"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// patchPreflightMsg is returned by the preflight command after checking for
// the patch script and fontforge availability.
type patchPreflightMsg struct {
	RunID  int
	Script string
	Fonts  []string
	Err    error
}

// patchFontDoneMsg is returned by the per-font command after patching and
// installing a single font.
type patchFontDoneMsg struct {
	RunID    int
	Index    int
	Produced string
	Err      error
}

// patchModel is the Bubbletea model for the font-patching flow.
type patchModel struct {
	cfg        platform.Config
	fonts      []string
	current    int
	completed  int
	status     string
	errText    string
	running    bool
	done       bool
	failed     bool
	cancelling bool
	termWidth  int
	termHeight int
	runID      int
	ctx        context.Context
	cancel     context.CancelFunc
	outDir     string
	script     string
	sp         spinner.Model
}

// newPatchModel creates a new patch model with the given config and terminal
// dimensions.
func newPatchModel(cfg platform.Config, w, h int) patchModel {
	return patchModel{
		cfg:        cfg,
		termWidth:  w,
		termHeight: h,
		sp:         spinner.New(),
	}
}

// resolveSourceFonts resolves the source fonts based on the platform.
//
// Termux: returns cfg.FontDest as a single source if it is a regular file,
//
//	otherwise returns an error.
//
// macOS/Linux: returns .ttf/.otf files (case-insensitive) in cfg.FontDest,
//
//	skipping names containing "Nerd" (case-insensitive).
//	If the directory is missing or has no font files, returns an error.
//	If all fonts were skipped (all are Nerd Fonts), returns a special error.
//
// Other platforms: returns an unsupported platform error.
func resolveSourceFonts(cfg platform.Config) ([]string, error) {
	switch cfg.Platform {
	case platform.Termux:
		// Termux: return the font file if it's a regular file
		fi, err := os.Stat(cfg.FontDest)
		if err != nil {
			return nil, fmt.Errorf("No active font found")
		}
		if !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("No active font found: %s is not a regular file", cfg.FontDest)
		}
		return []string{cfg.FontDest}, nil

	case platform.Linux, platform.MacOS:
		// macOS/Linux: find .ttf/.otf files, skipping Nerd Font names
		if _, err := os.Stat(cfg.FontDest); os.IsNotExist(err) {
			return nil, fmt.Errorf("No font files found in %s", cfg.FontDest)
		}

		entries, err := os.ReadDir(cfg.FontDest)
		if err != nil {
			return nil, fmt.Errorf("No font files found in %s", cfg.FontDest)
		}

		var fonts []string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			// Skip names containing "Nerd" (case-insensitive)
			if strings.Contains(name, "Nerd") || strings.Contains(name, "nerd") {
				continue
			}
			// Only include .ttf and .otf files
			ext := strings.ToLower(filepath.Ext(name))
			if ext != ".ttf" && ext != ".otf" {
				continue
			}
			fonts = append(fonts, filepath.Join(cfg.FontDest, name))
		}

		if len(fonts) == 0 {
			// Check if all fonts were Nerd Fonts
			if len(entries) > 0 {
				return nil, fmt.Errorf("All fonts are already Nerd Fonts. Nothing to patch.")
			}
			return nil, fmt.Errorf("No font files found in %s", cfg.FontDest)
		}
		return fonts, nil

	default:
		return nil, fmt.Errorf("unsupported platform: %s", cfg.Platform)
	}
}

// installPatched opens a font file and applies it via installer.ApplyFace.
func installPatched(fontPath string, cfg platform.Config) error {
	f, err := os.Open(fontPath)
	if err != nil {
		return fmt.Errorf("failed to open font file: %w", err)
	}
	defer f.Close()

	return installer.ApplyFace(f, filepath.Base(fontPath), cfg)
}

// Update handles messages for the patch model.
func (m patchModel) Update(msg tea.Msg) (patchModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.setSize(msg.Width, msg.Height)
		return m, nil

	case patchPreflightMsg:
		// If cancellation was requested, take terminal path immediately.
		if m.cancelling {
			m.cleanup()
			m.done = true
			m.failed = false
			m.status = "Cancelled."
			return m, nil
		}
		// Ignore stale messages with a mismatched runID.
		if msg.RunID != m.runID {
			return m, nil
		}
		if msg.Err != nil {
			// Preflight error — FAIL_FAST: set failed, errText, stop the queue, mark done.
			m.failed = true
			m.errText = msg.Err.Error()
			m.running = false
			m.done = true
			m.cleanup()
			m.status = m.errText
			return m, nil
		}
		// Passing preflight: set script, fonts, and running, then start the per-font command.
		m.script = msg.Script
		m.fonts = msg.Fonts
		m.running = true
		if len(m.fonts) > 0 {
			m.status = fmt.Sprintf("Patching %s...", filepath.Base(m.fonts[m.current]))
		} else {
			m.status = "Patching..."
		}
		m.errText = ""
		return m, m.patchOneCmd(m.current)

	case patchFontDoneMsg:
		// Ignore stale messages with a mismatched runID.
		if msg.RunID != m.runID {
			return m, nil
		}
		// If cancellation was requested (via Esc), treat this message as cancelled.
		if m.cancelling {
			m.cleanup()
			m.done = true
			m.failed = false
			m.status = "Cancelled."
			return m, nil
		}
		if msg.Err != nil {
			// Patch or install error — FAIL_FAST: mark done so the run is terminal.
			m.failed = true
			m.errText = msg.Err.Error()
			m.running = false
			m.done = true
			m.cleanup()
			m.status = m.errText
			return m, nil
		}
		// Success: one more font patched.
		m.completed++
		if m.current+1 < len(m.fonts) {
			// Continue with the next font — keep running=true so Esc is still handled.
			m.current++
			m.status = fmt.Sprintf("Patching %s...", filepath.Base(m.fonts[m.current]))
			m.errText = ""
			return m, m.patchOneCmd(m.current)
		}
		// All fonts done.
		m.done = true
		m.cleanup()
		m.status = fmt.Sprintf("Patched %d font(s) successfully!", m.completed)
		m.running = false
		return m, nil

	case tea.KeyMsg:
		if (isEsc(msg) || msg.String() == "ctrl+c") && m.runID > 0 && !m.done && !m.failed {
			m.cancelling = true
			m.stop()
			m.running = false
			m.status = "Cancelling..."
			// outDir is not removed here; cleanup happens when the in-flight
			// command's message arrives (after the child exits).
		}
		return m, nil
	}
	return m, nil
}

// patchOneCmd returns a tea.Cmd that runs patcher.Patch followed by
// installPatched, then returns a patchFontDoneMsg.
func (m *patchModel) patchOneCmd(index int) tea.Cmd {
	return func() tea.Msg {
		// Snapshot run-scoped values into locals to avoid reading live model fields
		// at execution time.
		runID := m.runID
		ctx := m.ctx
		script := m.script
		fontPath := m.fonts[index]
		outDir := m.outDir

		// Run the font-patcher script.
		produced, patchErr := patcher.Patch(ctx, script, fontPath, outDir)
		if patchErr != nil {
			return patchFontDoneMsg{
				RunID:    runID,
				Index:    index,
				Produced: "",
				Err:      patchErr,
			}
		}

		// Apply the produced font file.
		installErr := installPatched(produced, m.cfg)
		if installErr != nil {
			return patchFontDoneMsg{
				RunID:    runID,
				Index:    index,
				Produced: produced,
				Err:      installErr,
			}
		}

		return patchFontDoneMsg{
			RunID:    runID,
			Index:    index,
			Produced: produced,
			Err:      nil,
		}
	}
}

// stop cancels the in-context operation. It does NOT remove outDir; cleanup
// happens when the in-flight command's message arrives (after the child exits).
func (m *patchModel) stop() {
	if m.cancel != nil {
		m.cancel()
	}
}

// cleanup removes the output directory and clears outDir.
func (m *patchModel) cleanup() {
	os.RemoveAll(m.outDir)
	m.outDir = ""
}

// View returns the string representation of the patch model.
func (m patchModel) View() string {
	var s string

	s += "Patching Fonts\n"
	s += "\n"
	if len(m.fonts) > 0 {
		s += fmt.Sprintf("Font: %s\n", filepath.Base(m.fonts[m.current]))
	}
	s += fmt.Sprintf("(%d / %d)\n", m.completed, len(m.fonts))
	s += "\n"
	s += m.status
	s += "\n"
	if m.failed {
		s += m.errText + "\n"
	}
	s += "\n"
	s += renderPatchHelp("[Esc] Cancel", m.termWidth)

	return s
}

// renderPatchHelp returns the help text for the patch model.
func renderPatchHelp(shortCut string, termWidth int) string {
	return fmt.Sprintf("%s: %s", shortCut, "Cancel")
}

// setSize updates the terminal dimensions.
func (m *patchModel) setSize(w, h int) {
	if w > 0 {
		m.termWidth = w
	} else {
		m.termWidth = 60
	}
	if h > 0 {
		m.termHeight = h
	} else {
		m.termHeight = 24
	}
}

// resetRun resets all run-scoped fields to their initial values.
// Must be called before start() sets up a new run, after any previous
// ctx has been cancelled and outDir has been cleaned up.
func (m *patchModel) resetRun() {
	m.cancelling = false
	m.done = false
	m.failed = false
	m.running = false
	m.status = ""
	m.errText = ""
	m.script = ""
	m.completed = 0
	m.current = 0
	m.outDir = ""
	m.ctx = nil
	m.cancel = nil
}

// start sets up the model for font patching. It increments runID, creates a
// context via context.WithCancel, and creates an output directory via
// os.MkdirTemp. The returned tea.Cmd runs patcher.FindScript() then
// patcher.CheckFontforge(); on success it returns patchPreflightMsg.
func (m *patchModel) start() tea.Cmd {
	// First, cancel any previous ctx and cleanup any existing outDir
	// to prevent state leaks from a prior run (e.g. restart after Esc).
	if m.cancel != nil {
		m.cancel()
	}
	m.cleanup()

	// Then reset all run-scoped fields structurally in one assignment.
	m.resetRun()

	m.runID++
	var err error
	m.ctx, m.cancel = context.WithCancel(context.Background())
	m.outDir, err = os.MkdirTemp(m.cfg.TmpDir, "patch-")
	if err != nil {
		return func() tea.Msg { return patchPreflightMsg{RunID: m.runID, Err: err} }
	}

	return func() tea.Msg {
		// Snapshot runID as a local to avoid stale in-flight commands emitting
		// messages tagged with the new runID after a restart.
		runID := m.runID

		script, findErr := patcher.FindScript()
		if findErr != nil {
			return patchPreflightMsg{RunID: runID, Script: "", Err: findErr}
		}

		checkErr := patcher.CheckFontforge()
		if checkErr != nil {
			return patchPreflightMsg{RunID: runID, Script: script, Err: checkErr}
		}

		// Resolve source fonts.
		fonts, resolveErr := resolveSourceFonts(m.cfg)
		if resolveErr != nil {
			return patchPreflightMsg{RunID: runID, Script: script, Err: resolveErr}
		}

		return patchPreflightMsg{RunID: runID, Script: script, Fonts: fonts, Err: nil}
	}
}
