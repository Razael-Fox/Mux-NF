package tui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/downloader"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/installflow"
	"github.com/Razael-Fox/Mux-NF/internal/logger"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

type itemState int

const (
	itemPending itemState = iota
	itemActive
	itemDone
	itemSkipped
	itemFailed
)

// maxExtractedLog caps the scrolling "extracted files" feed kept in memory.
const maxExtractedLog = 100

// choiceRequest asks the UI to pick which font file inside an archive should be
// applied as the active Termux font.
type choiceRequest struct {
	asset       string
	files       []installer.FontFile
	recommended string
}

// decisionRequest asks the user whether to install a freshly downloaded font
// now or keep it cached for later.
type decisionRequest struct {
	asset string
}

// activeFontJob re-applies the font that was active when the profile was
// backed up, after the cached archives have been restored.
type activeFontJob struct {
	archive string
	face    string
	hash    string
	verify  bool
}

type processEvent struct {
	index     int
	state     itemState
	status    string
	kind      statusKind
	progress  float64
	allDone   bool
	extracted string
	fontFiles []string
	choice    *choiceRequest
	decision  *decisionRequest
}

// panelEntry is a font file of the current archive shown in the extraction
// panel; Done becomes true once the file has been extracted.
type panelEntry struct {
	Name string
	Done bool
}

type progressMsg processEvent

type finishProcessingMsg struct{}

// resultTickMsg advances the scrolling restore-result text.
type resultTickMsg struct{}

const (
	resultTickInterval = 120 * time.Millisecond
	// resultPauseTicks is the minimum pause at each end of the marquee; the
	// longer the text, the longer the reader gets.
	resultPauseTicks = 8
)

func resultTick() tea.Cmd {
	if reducedMotion() {
		return nil
	}
	return tea.Tick(resultTickInterval, func(time.Time) tea.Msg { return resultTickMsg{} })
}

type progressModel struct {
	cfg        platform.Config
	fonts      []github.FontAsset
	states     []itemState
	currentIdx int
	statusText string
	progress   float64
	finished   bool
	errCount   int
	termWidth  int
	termHeight int
	ch         chan processEvent
	choiceCh   chan string
	decisionCh chan bool
	cancel     context.CancelFunc

	// askInstallConfirm enables install-now-or-later (install now / later).
	askInstallConfirm bool
	// askFileChoice enables the Termux font-file picker after the user chooses
	// to install now. Restore-profile batches disable it.
	askFileChoice bool
	// active is re-applied after the queue; holdResult keeps the final result
	// on screen until the user dismisses it (restore profile).
	active      *activeFontJob
	holdResult  bool
	finalStatus string
	finalKind   statusKind
	// resultFrame drives the left-scrolling (marquee) restore result.
	resultAnimating bool
	resultFrame     int

	panel []panelEntry

	// install-now-or-later: install-now-or-later confirmation.
	deciding       bool
	decisionAsset  string
	decisionCursor int

	choosing          bool
	choiceAsset       string
	choiceFiles       []installer.FontFile
	choiceCursor      int
	choiceRecommended string
	// choiceSearch filters the font-file picker; shown on demand via keybind.
	choiceSearch       textinput.Model
	choiceSearchActive bool

	glowActive bool
	glowFrame  int

	// statusKind drives which animation state the comet animation renders.
	statusKind      statusKind
	lastFailure     string
	lastFailureKind statusKind
}

func newProgressModel(cfg platform.Config, fonts []github.FontAsset, termWidth, termHeight int) progressModel {
	states := make([]itemState, len(fonts))
	csi := textinput.New()
	csi.Prompt = ""
	csi.Placeholder = "type to filter..."
	csi.TextStyle = StyleText
	csi.PlaceholderStyle = StyleDim

	m := progressModel{
		cfg:          cfg,
		fonts:        fonts,
		states:       states,
		statusText:   "Preparing...",
		ch:           make(chan processEvent, 64),
		choiceSearch: csi,
	}
	m.setSize(termWidth, termHeight)
	return m
}

func (m *progressModel) setSize(termWidth, termHeight int) {
	if termWidth <= 0 {
		termWidth = 60
	}
	if termHeight <= 0 {
		termHeight = 24
	}
	m.termWidth = termWidth
	m.termHeight = termHeight
}

func (m *progressModel) start() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.choiceCh = make(chan string, 1)
	m.decisionCh = make(chan bool, 1)

	go runProcessQueue(ctx, m.cfg, m.fonts, m.choiceCh, m.decisionCh, m.askInstallConfirm, m.askFileChoice, m.active, m.ch)
	return waitForProcessEvent(m.ch)
}

func (m *progressModel) stop() {
	if m.cancel != nil {
		m.cancel()
	}
}

func waitForProcessEvent(ch <-chan processEvent) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return finishProcessingMsg{}
		}
		return progressMsg(ev)
	}
}

// needsFontChoice reports whether the user should pick a font file before
// installing. Only the single-font Termux setup exposes this choice.
func needsFontChoice(cfg platform.Config, files []installer.FontFile) bool {
	return cfg.Platform == platform.Termux && len(files) > 1
}

func runProcessQueue(ctx context.Context, cfg platform.Config, fonts []github.FontAsset, choiceCh <-chan string, decisionCh <-chan bool, askInstallConfirm, askFileChoice bool, active *activeFontJob, ch chan<- processEvent) {
	defer close(ch)

	for i, font := range fonts {
		if ctx.Err() != nil {
			return
		}

		zipPath := filepath.Join(cfg.CacheDir, font.Name)
		syncProbes()
		downloadStarted := false
		cached, ensureErr := installflow.EnsureCached(ctx, cfg, font, func(_, _ int64, ratio float64) {
			if !downloadStarted {
				downloadStarted = true
				ch <- processEvent{
					index:    i,
					state:    itemActive,
					status:   "Downloading...",
					kind:     statusDownloading,
					progress: 0,
				}
			}
			select {
			case ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Downloading...",
				kind:     statusDownloading,
				progress: ratio,
			}:
			default:
			}
		})
		if ensureErr != nil {
			if ctx.Err() != nil {
				return // cancelled by the user; don't report a spurious failure
			}
			kind, msg := failureStatus(ensureErr)
			var failure *installflow.Failure
			switch {
			case errors.As(ensureErr, &failure) && failure.Kind == installflow.KindDiskFull:
				logger.Write(cfg.LogFile, fmt.Sprintf("Not enough disk space for %s", font.Name))
			case errors.As(ensureErr, &failure) && failure.Kind == installflow.KindMemory:
				logger.Write(cfg.LogFile, fmt.Sprintf("Low memory, skipping %s", font.Name))
			default:
				logger.Write(cfg.LogFile, fmt.Sprintf("Failed to download %s: %v", font.Name, ensureErr))
			}
			ch <- processEvent{
				index:  i,
				state:  itemFailed,
				status: msg,
				kind:   kind,
			}
			continue
		}
		if cached {
			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Using cached archive...",
				progress: 0.9,
			}
		} else {
			logger.Write(cfg.LogFile, fmt.Sprintf("Downloaded %s successfully.", font.Name))
		}

		if ctx.Err() != nil {
			return
		}

		// Re-check memory right before extraction; archives can decompress far
		// larger than the downloaded zip.
		if err := installflow.CheckExtractMemory(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Write(cfg.LogFile, fmt.Sprintf("Low memory before installing %s", font.Name))
			kind, msg := failureStatus(err)
			ch <- processEvent{index: i, state: itemFailed, status: msg, kind: kind}
			continue
		}

		// List font files once for both the panel and the Termux picker.
		entry := ""
		status := "Extracting & installing..."
		files, listErr := installer.ListFontFiles(zipPath)
		if listErr == nil {
			names := make([]string, len(files))
			for idx := range files {
				names[idx] = files[idx].Name
			}
			ch <- processEvent{
				index:     i,
				state:     itemActive,
				status:    "Preparing font files...",
				progress:  0.9,
				fontFiles: names,
			}
		}

		// install-now-or-later: the font is ready; ask whether to install now or
		// later. No Termux font-file question is asked before this.
		installNow := true
		if askInstallConfirm {
			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Ready to install.",
				progress: 0.9,
				decision: &decisionRequest{asset: font.Name},
			}

			select {
			case installNow = <-decisionCh:
			case <-ctx.Done():
				return
			}
		}

		if !installNow {
			// Keep the downloaded/cached archive; do not install.
			ch <- processEvent{
				index:    i,
				state:    itemSkipped,
				status:   "Saved (install later)",
				progress: 1.0,
			}
			continue
		}

		if ctx.Err() != nil {
			return
		}

		// Termux can only activate one font file at a time, so let the user
		// choose which .ttf/.otf from the archive should be applied. This is
		// asked only after choosing "install now", per-font, in sequence.
		if listErr == nil && askFileChoice && needsFontChoice(cfg, files) {
			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Waiting for font file selection...",
				progress: 0.9,
				choice: &choiceRequest{
					asset:       font.Name,
					files:       files,
					recommended: installer.RecommendedEntry(files),
				},
			}

			select {
			case entry = <-choiceCh:
				status = "Applying selected font file..."
			case <-ctx.Done():
				return
			}
		}

		ch <- processEvent{
			index:    i,
			state:    itemActive,
			status:   status,
			progress: 0.9,
		}

		err := installflow.InstallCached(zipPath, entry, cfg, func(name string) {
			ch <- processEvent{
				index:     i,
				state:     itemActive,
				status:    "Extracted " + name,
				progress:  0.9,
				extracted: name,
			}
		})
		if err != nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Failed to install %s: %v", font.Name, err))
			kind, msg := failureStatus(err)
			ch <- processEvent{
				index:  i,
				state:  itemFailed,
				status: msg,
				kind:   kind,
			}
			continue
		}

		logger.Write(cfg.LogFile, fmt.Sprintf("Installed %s successfully.", font.Name))
		ch <- processEvent{
			index:    i,
			state:    itemDone,
			status:   "Installed",
			progress: 1.0,
		}
	}

	lastIdx := len(fonts) - 1
	finalStatus := "Completed!"
	finalKind := statusInfo
	if active != nil && ctx.Err() == nil {
		finalStatus, finalKind = applyActiveFont(ctx, cfg, active, lastIdx, ch)
	}

	ch <- processEvent{
		index:    lastIdx,
		state:    itemDone,
		status:   finalStatus,
		kind:     finalKind,
		progress: 1.0,
		allDone:  true,
	}
}

// applyActiveFont re-applies the backed-up active face after a restore. The
// archive is restored from the cache or downloaded; with verify enabled, a
// hash mismatch skips it instead of installing corrupt bytes. It reports the
// final status line and its kind.
func applyActiveFont(ctx context.Context, cfg platform.Config, job *activeFontJob, index int, ch chan<- processEvent) (string, statusKind) {
	ch <- processEvent{index: index, state: itemActive, status: "Re-applying active font...", progress: 0.9}

	zipPath := filepath.Join(cfg.CacheDir, job.archive)
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		if err := downloader.Download(ctx, github.DirectDownloadBase+job.archive, zipPath, nil); err != nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Failed to download active font archive %s: %v", job.archive, err))
			return "Active font not restored. Choose it in Switch Active Font.", statusError
		}
	}

	if job.verify && job.hash != "" {
		got, ok := installer.EntryHash(zipPath, job.face)
		if !ok || got != job.hash {
			logger.Write(cfg.LogFile, fmt.Sprintf("Checksum mismatch for active font in %s; restore skipped it.", job.archive))
			return fmt.Sprintf("Checksum mismatch for %s. The backup may be corrupt. Restore skipped it.", job.archive), statusError
		}
	}

	if err := installer.InstallSelected(zipPath, job.face, cfg, nil); err != nil {
		logger.Write(cfg.LogFile, fmt.Sprintf("Failed to re-apply active font %s: %v", job.face, err))
		return "Active font not restored. Choose it in Switch Active Font.", statusError
	}
	logger.Write(cfg.LogFile, fmt.Sprintf("Re-applied active font %s from %s.", job.face, job.archive))
	return "Active font re-applied: " + path.Base(job.face), statusInfo
}

func (m *progressModel) addExtracted(name string) {
	found := false
	for i := range m.panel {
		if m.panel[i].Name == name {
			m.panel[i].Done = true
			found = true
			break
		}
	}
	if !found {
		if len(m.panel) >= maxExtractedLog {
			m.panel = m.panel[len(m.panel)-maxExtractedLog+1:]
		}
		m.panel = append(m.panel, panelEntry{Name: name, Done: true})
	}

}

func (m *progressModel) setFontFiles(names []string) {
	if len(names) > maxExtractedLog {
		names = names[len(names)-maxExtractedLog:]
	}
	m.panel = make([]panelEntry, 0, len(names))
	for _, name := range names {
		m.panel = append(m.panel, panelEntry{Name: name})
	}
}

func (m progressModel) doneCount() int {
	done := 0
	for _, entry := range m.panel {
		if entry.Done {
			done++
		}
	}
	return done
}

func (m progressModel) Update(msg tea.Msg) (progressModel, tea.Cmd) {
	switch msg := msg.(type) {
	case progressMsg:
		ev := processEvent(msg)
		if ev.decision != nil {
			// The queue is blocked until a decision is sent on decisionCh.
			m.deciding = true
			m.decisionAsset = ev.decision.asset
			m.decisionCursor = 0
			m.statusText = ev.status
			m.progress = ev.progress
			m.statusKind = statusInfo
			m.glowActive = false
			return m, nil
		}

		if ev.choice != nil {
			// The queue is blocked until a selection is sent on choiceCh.
			m.choosing = true
			m.choiceAsset = ev.choice.asset
			m.choiceFiles = ev.choice.files
			m.choiceRecommended = ev.choice.recommended
			m.choiceCursor = recommendedIndex(ev.choice.files, ev.choice.recommended)
			m.statusText = ev.status
			m.progress = ev.progress
			m.statusKind = statusKindFromStatus(ev.status)
			m.glowActive = m.statusKind.animates()
			return m, nil
		}

		if ev.fontFiles != nil {
			m.setFontFiles(ev.fontFiles)
		}
		if ev.extracted != "" {
			m.addExtracted(ev.extracted)
		}

		kind := ev.kind
		if kind == statusInfo {
			kind = statusKindFromStatus(ev.status)
		}

		if ev.index >= 0 && ev.index < len(m.states) {
			m.currentIdx = ev.index
			m.states[ev.index] = ev.state
			if ev.state == itemFailed {
				m.errCount++
				if kind == statusInfo {
					kind = statusError
				}
				m.lastFailure = ev.status
				m.lastFailureKind = kind
			}
		}

		if kind != m.statusKind {
			m.glowFrame = 0 // restart the animation phase on a state change
		}
		m.statusKind = kind
		m.statusText = ev.status
		m.progress = ev.progress

		if ev.allDone {
			m.finished = true
			m.finalStatus = ev.status
			m.finalKind = kind
			if m.errCount > 0 && m.lastFailure != "" {
				// Keep a clear reason visible instead of hiding it behind "Completed".
				m.statusText = m.lastFailure
				m.statusKind = m.lastFailureKind
			}
			animating := m.statusKind.animates()
			m.glowActive = animating
			if m.holdResult {
				// Restore results stay until dismissed; long text scrolls left.
				m.glowActive = false
				if ansi.StringWidth(m.statusText) > m.statusWidth() {
					m.resultAnimating = true
					m.resultFrame = 0
					return m, resultTick()
				}
				return m, nil
			}
			delay := 2500 * time.Millisecond
			if m.errCount > 0 {
				delay = 4 * time.Second
			}
			finishCmd := tea.Tick(delay, func(time.Time) tea.Msg {
				return finishProcessingMsg{}
			})
			if animating {
				return m, tea.Batch(finishCmd, glowTick())
			}
			return m, finishCmd
		}

		wantGlow := kind.animates()
		if wantGlow && !m.glowActive {
			m.glowActive = true
			return m, tea.Batch(waitForProcessEvent(m.ch), glowTick())
		}
		m.glowActive = wantGlow
		return m, waitForProcessEvent(m.ch)

	case glowTickMsg:
		if !m.glowActive {
			return m, nil
		}
		m.glowFrame++
		return m, glowTick()

	case resultTickMsg:
		if !m.resultAnimating {
			return m, nil
		}
		m.resultFrame++
		return m, resultTick()

	case tea.KeyMsg:
		if m.deciding {
			return m.handleDecisionKey(msg)
		}
		if m.choosing {
			return m.handleChoiceKey(msg)
		}
		if m.finished && (msg.String() == "enter" || msg.String() == "esc" || msg.String() == " ") {
			m.resultAnimating = false
			return m, func() tea.Msg { return finishProcessingMsg{} }
		}
		if msg.String() == "esc" {
			m.stop()
			return m, func() tea.Msg { return backMsg{} }
		}
	}
	return m, nil
}

func (m progressModel) handleChoiceKey(msg tea.KeyMsg) (progressModel, tea.Cmd) {
	key := msg.String()

	// Search keybind: "/" reveals the search component; type normally after.
	if key == "/" && !m.choiceSearchActive {
		m.choiceSearchActive = true
		m.choiceSearch.Focus()
		return m, blinkCmd()
	}

	if m.choiceSearchActive {
		// Esc closes search and clears the filter instead of cancelling.
		if key == "esc" {
			m.choiceSearchActive = false
			m.choiceSearch.Blur()
			m.choiceSearch.SetValue("")
			m.clampChoiceCursor()
			return m, nil
		}
		// Enter applies the highlighted file; arrows still move the cursor.
		if key != "enter" && key != "up" && key != "down" && key != "pgup" && key != "pgdown" && key != " " {
			var cmd tea.Cmd
			m.choiceSearch, cmd = m.choiceSearch.Update(msg)
			m.clampChoiceCursor()
			return m, cmd
		}
	}

	files := m.filteredChoiceFiles()
	n := len(files)
	switch {
	case isEsc(msg):
		m.stop()
		m.choosing = false
		m.choiceSearchActive = false
		return m, func() tea.Msg { return backMsg{} }
	case isUp(msg):
		if n > 0 {
			m.choiceCursor = (m.choiceCursor - 1 + n) % n
		}
	case isDown(msg):
		if n > 0 {
			m.choiceCursor = (m.choiceCursor + 1) % n
		}
	case key == "pgup":
		if n > 0 {
			m.choiceCursor -= m.choicePageSize()
			if m.choiceCursor < 0 {
				m.choiceCursor = 0
			}
		}
	case key == "pgdown":
		if n > 0 {
			m.choiceCursor += m.choicePageSize()
			if m.choiceCursor >= n {
				m.choiceCursor = n - 1
			}
		}
	case isHome(msg):
		m.choiceCursor = 0
	case isEnd(msg):
		if n > 0 {
			m.choiceCursor = n - 1
		}
	case isEnter(msg) || key == " ":
		if n == 0 {
			return m, nil // no matching file; cannot select
		}
		chosen := files[m.choiceCursor]
		m.choosing = false
		m.choiceSearchActive = false
		m.choiceSearch.SetValue("")
		m.statusText = "Applying " + chosen.Name + "..."
		if m.choiceCh != nil {
			select {
			case m.choiceCh <- chosen.Entry:
			default:
			}
		}
		return m, waitForProcessEvent(m.ch)
	}
	return m, nil
}

// handleDecisionKey handles install-now-or-later: install now or later.
// Esc means "Later" — the safe choice, matching confirm dialogs where Esc
// is the non-destructive default.
func (m progressModel) handleDecisionKey(msg tea.KeyMsg) (progressModel, tea.Cmd) {
	switch {
	case isToggle(msg):
		m.decisionCursor = 1 - m.decisionCursor
	case msg.String() == "y":
		return m.sendDecision(true)
	case msg.String() == "n", isEsc(msg):
		return m.sendDecision(false)
	case isEnter(msg) || msg.String() == " ":
		return m.sendDecision(m.decisionCursor == 0)
	}
	return m, nil
}

func (m progressModel) sendDecision(installNow bool) (progressModel, tea.Cmd) {
	m.deciding = false
	if m.decisionCh != nil {
		select {
		case m.decisionCh <- installNow:
		default:
		}
	}
	return m, waitForProcessEvent(m.ch)
}

// filteredChoiceFiles returns choice files matching the search query.
func (m progressModel) filteredChoiceFiles() []installer.FontFile {
	q := strings.ToLower(strings.TrimSpace(m.choiceSearch.Value()))
	if q == "" {
		return m.choiceFiles
	}
	out := make([]installer.FontFile, 0, len(m.choiceFiles))
	for _, f := range m.choiceFiles {
		if strings.Contains(strings.ToLower(f.Name), q) || strings.Contains(strings.ToLower(f.Entry), q) {
			out = append(out, f)
		}
	}
	return out
}

func (m *progressModel) clampChoiceCursor() {
	n := len(m.filteredChoiceFiles())
	if m.choiceCursor >= n {
		m.choiceCursor = n - 1
	}
	if m.choiceCursor < 0 {
		m.choiceCursor = 0
	}
}

func recommendedIndex(files []installer.FontFile, entry string) int {
	for i, f := range files {
		if f.Entry == entry {
			return i
		}
	}
	return 0
}

// extractWindow returns how many font files fit in the scrolling panel.
func (m progressModel) extractWindow() int {
	if len(m.panel) == 0 || m.termHeight < 20 {
		return 0
	}
	limit := 3
	switch {
	case m.termHeight >= 32:
		limit = 5
	case m.termHeight >= 26:
		limit = 4
	}
	// Once finished, only the files actually extracted stay listed; pending
	// faces the user did not pick are not shown as unfinished work.
	count := len(m.panel)
	if m.finished {
		count = m.doneCount()
	}
	if count < limit {
		return count
	}
	return limit
}

func (m progressModel) choicePageSize() int {
	size := m.termHeight - 18
	if size < 3 {
		size = 3
	}
	return size
}

func (m progressModel) View() string {
	if m.deciding {
		return m.decisionView()
	}
	if m.choosing {
		return m.choiceView()
	}
	return m.progressView()
}

// statusWidth is the space available for the status text.
func (m progressModel) statusWidth() int {
	w := m.termWidth - 14
	if w < 12 {
		w = 12
	}
	return w
}

// marqueeGap separates the end of the text from its restart while looping.
const marqueeGap = 6

// fadeSteps is the color strength of each fading cell, from the edge inward.
var fadeSteps = []float64{0.15, 0.35, 0.55, 0.75}

// marqueeWindow returns a width-wide slice of s that scrolls left and loops
// seamlessly (the start follows the end), pausing briefly each time the start
// is in view. The pause grows with the text so it can be read. moving reports
// whether the text is actually sliding, so the fade can hide while paused.
func (m progressModel) marqueeWindow(s string, width int) (text string, moving bool) {
	text, moving = marqueeText(s, width, m.resultFrame)
	return text, m.resultAnimating && moving
}

// marqueeText returns a width-wide slice of s that scrolls left and loops
// seamlessly (the start follows the end), pausing briefly each time the start
// is in view. It is shared by the restore result and the backup face list.
func marqueeText(s string, width, frame int) (text string, moving bool) {
	runes := []rune(s)
	if width <= 0 || len(runes) <= width {
		return s, false
	}
	loop := append(append([]rune{}, runes...), []rune(strings.Repeat(" ", marqueeGap))...)
	period := len(loop)
	pause := resultPauseTicks + len(runes)/6
	f := frame % (pause + period)
	off := 0
	if f >= pause {
		off = f - pause
	}
	out := make([]rune, width)
	for i := range out {
		out[i] = loop[(off+i)%period]
	}
	// shortcut: rune count stands in for display cells; face names are ASCII.
	return string(out), off > 0
}

// fadeStatus dims the outermost cells in steps, blending toward the theme
// background so the marquee edges fade out instead of being cut off. Terminals
// have no alpha, so the blend is the portable approximation.
func fadeStatus(text string, style lipgloss.Style, fade int) string {
	runes := []rune(text)
	if fade <= 0 || len(runes) <= fade*2 {
		return style.Render(text)
	}
	if fade > len(fadeSteps) {
		fade = len(fadeSteps)
	}
	level := func(i int) int {
		edge := i
		if len(runes)-1-i < edge {
			edge = len(runes) - 1 - i
		}
		if edge < fade {
			return edge
		}
		return -1
	}

	var b strings.Builder
	for i := 0; i < len(runes); {
		l := level(i)
		j := i
		for j < len(runes) && level(j) == l {
			j++
		}
		segment := string(runes[i:j])
		if l >= 0 {
			b.WriteString(style.Foreground(fadeColor(style, fadeSteps[l])).Render(segment))
		} else {
			b.WriteString(style.Render(segment))
		}
		i = j
	}
	return b.String()
}

// fadeColor blends the style's foreground toward the theme background.
func fadeColor(style lipgloss.Style, strength float64) lipgloss.Color {
	fg, ok := style.GetForeground().(lipgloss.Color)
	if !ok {
		return ColorDim
	}
	return blendHex(fg, ColorBackground, 1-strength)
}

func (m progressModel) progressView() string {
	var b strings.Builder
	maxLineW := m.termWidth - 4
	if maxLineW < 24 {
		maxLineW = 24
	}

	total := len(m.fonts)
	displayIdx := m.currentIdx + 1
	if displayIdx > total {
		displayIdx = total
	}

	b.WriteString(fmt.Sprintf("  %s  %s\n\n",
		StyleTitle.Render("Installing Fonts"),
		StyleDim.Render(fmt.Sprintf("(%d / %d)", displayIdx, total)),
	))

	currentName := ""
	if m.currentIdx >= 0 && m.currentIdx < total {
		currentName = m.fonts[m.currentIdx].Name
	}

	b.WriteString(fmt.Sprintf("  %s  %s\n",
		StyleDim.Render("Font   :"),
		StyleText.Render(ansi.Truncate(currentName, maxLineW-10, "…")),
	))

	statusMsg := m.statusText
	kind := m.statusKind
	if kind == statusInfo {
		kind = statusKindFromStatus(statusMsg)
	}
	statusStyle := statusStyleForKind(kind)
	if m.finished {
		if m.errCount > 0 {
			if m.lastFailure != "" {
				statusMsg = m.lastFailure
				kind = m.lastFailureKind
			} else {
				statusMsg = fmt.Sprintf("Completed with %d error(s)", m.errCount)
				kind = statusError
			}
			statusStyle = statusStyleForKind(kind)
		} else if m.finalStatus != "" && m.finalStatus != "Completed!" {
			statusMsg = m.finalStatus
			kind = m.finalKind
			statusStyle = statusStyleForKind(kind)
			if kind == statusInfo {
				statusStyle = StyleSuccess
			}
		} else if m.holdResult {
			statusMsg = "Profile restored"
			statusStyle = StyleSuccess
			kind = statusInfo
		} else {
			statusMsg = "All fonts installed successfully!"
			statusStyle = StyleSuccess
			kind = statusInfo
		}
	}
	statusWidth := maxLineW - 10
	if statusWidth < 12 {
		statusWidth = 12
	}
	if m.finished && m.holdResult {
		// Long restore results scroll left like a store display, pausing at
		// the start so the message can be read. The side padding gives the
		// fade room, and the fade only shows while the text is moving.
		inner := statusWidth - 1
		statusLabel, moving := m.marqueeWindow(statusMsg, inner)
		field := statusLabel + " "
		fade := 0
		if moving {
			fade = len(fadeSteps)
		}
		b.WriteString(fmt.Sprintf("  %s  %s\n\n", StyleDim.Render("Status :"), fadeStatus(field, statusStyle, fade)))
	} else {
		statusLabel := ansi.Truncate(statusMsg, statusWidth, "…")
		statusRendered := statusStyle.Render(statusLabel)
		if m.glowActive && kind.animates() {
			statusRendered = renderStatusText(kind, statusLabel, m.glowFrame)
		}
		b.WriteString(fmt.Sprintf("  %s  %s\n\n",
			StyleDim.Render("Status :"),
			statusRendered,
		))
	}

	barWidth := m.termWidth - 12
	if barWidth < 14 {
		barWidth = 14
	}
	if barWidth > 48 {
		barWidth = 48
	}
	filled := int(math.Round(float64(barWidth) * m.progress))
	if filled < 0 {
		filled = 0
	}
	if filled > barWidth {
		filled = barWidth
	}
	pct := int(math.Round(m.progress * 100))

	bar := StyleSecondary.Render(strings.Repeat("█", filled)) +
		StyleDim.Render(strings.Repeat("░", barWidth-filled)) +
		fmt.Sprintf("  %s", StyleText.Render(fmt.Sprintf("%d%%", pct)))
	b.WriteString("  " + bar + "\n\n")

	extractLines := m.extractWindow()
	// The Termux note is hidden while the extraction panel is visible so both
	// containers never compete for the same vertical space.
	showNote := m.cfg.Platform == platform.Termux && total > 1 && extractLines == 0

	// Window the queue list if many fonts are queued so we fit cleanly inside termHeight.
	maxItems := m.termHeight - 15
	if extractLines > 0 {
		maxItems -= extractLines + 3 // box borders + separating blank line
	}
	if showNote {
		maxItems -= 4
	}
	if m.holdResult {
		maxItems -= 2
	}
	if maxItems < 3 {
		maxItems = 3
	}

	start := 0
	end := total
	if total > maxItems {
		start = m.currentIdx - maxItems/2
		if start < 0 {
			start = 0
		}
		end = start + maxItems
		if end > total {
			end = total
			start = end - maxItems
		}
	}

	for i := start; i < end; i++ {
		f := m.fonts[i]
		switch m.states[i] {
		case itemDone:
			name := ansi.Truncate(f.Name, maxLineW-3, "…")
			b.WriteString(fmt.Sprintf("  %s  %s\n", StyleSuccess.Render("✓"), StyleSuccess.Render(name)))
		case itemSkipped:
			name := ansi.Truncate(f.Name, maxLineW-3, "…")
			b.WriteString(fmt.Sprintf("  %s  %s\n", StyleDim.Render("○"), StyleDim.Render(name)))
		case itemFailed:
			name := ansi.Truncate(f.Name, maxLineW-3, "…")
			b.WriteString(fmt.Sprintf("  %s  %s\n", StyleError.Render("✗"), StyleError.Render(name)))
		case itemActive:
			suffix := " ← processing"
			name := ansi.Truncate(f.Name, maxLineW-3-len(suffix), "…")
			b.WriteString(fmt.Sprintf("  %s  %s%s\n",
				StyleSecondary.Render("…"),
				StyleSecondary.Render(name),
				StyleDim.Render(suffix),
			))
		default:
			name := ansi.Truncate(f.Name, maxLineW-3, "…")
			b.WriteString(fmt.Sprintf("  %s  %s\n", StyleDim.Render("-"), StyleDim.Render(name)))
		}
	}

	if extractLines > 0 {
		b.WriteString("\n" + m.renderExtractedBox(extractLines, maxLineW))
	}

	if showNote {
		noteText := StyleWarning.Render("Note: On Termux, only one font is active at a time. Archives with several faces ask which .ttf/.otf file to apply.")
		b.WriteString("\n" + renderWrappedBox(StyleNoteBox, noteText, m.termWidth, 2))
	}

	if m.finished && m.holdResult {
		b.WriteString("\n  " + StyleDim.Render("[Enter] Continue"))
	}

	return b.String()
}

// renderExtractedBox renders the font-file feed in its own container. While an
// archive is being processed, every .ttf/.otf it contains is listed (✓ once
// extracted, · while pending) and the window follows the newest extracted file,
// so longer archives visibly scroll from bottom to top.
func (m progressModel) renderExtractedBox(lines, maxLineW int) string {
	entries := m.panel
	if m.finished {
		entries = make([]panelEntry, 0, len(m.panel))
		for _, e := range m.panel {
			if e.Done {
				entries = append(entries, e)
			}
		}
	}
	total := len(entries)
	done := 0
	for _, e := range entries {
		if e.Done {
			done++
		}
	}

	start := 0
	if total > lines {
		anchor := 0
		for i := range entries {
			if entries[i].Done {
				anchor = i
			}
		}
		start = anchor - lines + 1
		if start < 0 {
			start = 0
		}
		if start+lines > total {
			start = total - lines
		}
	}
	end := start + lines
	if end > total {
		end = total
	}

	titleText := fmt.Sprintf("Extracted Font Files (%d)", done)
	titleStyle := StyleSuccess
	if !m.finished && done < len(m.panel) {
		titleText = fmt.Sprintf("Font Files · %d/%d extracted", done, len(m.panel))
		titleStyle = StyleAccent
	}
	title := titleStyle.Render(titleText)

	nameWidth := maxLineW - 6
	if nameWidth < 12 {
		nameWidth = 12
	}

	body := make([]string, 0, end-start)
	for _, entry := range entries[start:end] {
		if entry.Done {
			body = append(body, StyleSuccess.Render("✓ ")+StyleText.Render(ansi.Truncate(entry.Name, nameWidth, "…")))
		} else {
			body = append(body, StyleDim.Render("· ")+StyleDim.Render(ansi.Truncate(entry.Name, nameWidth, "…")))
		}
	}

	content := title + "\n" + strings.Join(body, "\n")
	return renderWrappedBox(StyleExtractBox, content, m.termWidth, 2)
}

func (m progressModel) choiceView() string {
	var b strings.Builder
	maxLineW := m.termWidth - 4
	if maxLineW < 24 {
		maxLineW = 24
	}

	b.WriteString(fmt.Sprintf("  %s\n\n", StyleTitle.Render("Select Font File to Apply")))
	b.WriteString(fmt.Sprintf("  %s  %s\n\n",
		StyleDim.Render("Archive :"),
		StyleText.Render(ansi.Truncate(m.choiceAsset, maxLineW-10, "…")),
	))

	note := StyleWarning.Render("Termux activates a single font file. Choose the .ttf/.otf face to install as ~/.termux/font.ttf.")
	noteBox := renderWrappedBox(StyleNoteBox, note, m.termWidth, 2)
	b.WriteString(noteBox + "\n\n")

	// Search component, hidden by default; reveal with "/".
	searchLines := 0
	if m.choiceSearchActive {
		searchW := maxLineW - 4
		if searchW < 24 {
			searchW = 24
		}
		searchContent := StyleSecondary.Render("Search: ") + m.choiceSearch.View()
		searchBox := StyleSearchBox.Width(searchW).Render(searchContent)
		for _, line := range strings.Split(searchBox, "\n") {
			b.WriteString("  " + line + "\n")
		}
		searchLines = strings.Count(searchBox, "\n") + 2
		b.WriteString("\n")
	}

	files := m.filteredChoiceFiles()

	// Keep the list, count line, and footer inside the viewport.
	noteLines := strings.Count(noteBox, "\n") + 1
	listSpace := m.termHeight - 5 - (4 + noteLines + 4) - searchLines
	if listSpace < 3 {
		listSpace = 3
	}

	total := len(files)
	if total == 0 {
		b.WriteString("  " + StyleError.Render("No matching files found.") + "\n")
	}

	windowSize := total
	if windowSize > listSpace {
		windowSize = listSpace
	}

	start := 0
	if m.choiceCursor >= windowSize && windowSize > 0 {
		start = m.choiceCursor - windowSize + 1
	}
	if start+windowSize > total {
		start = total - windowSize
	}
	if start < 0 {
		start = 0
	}
	end := start + windowSize

	for i := start; i < end; i++ {
		f := files[i]
		cursor := "  "
		nameStyle := StyleText
		if i == m.choiceCursor {
			cursor = StyleAccent.Render("❯ ")
			nameStyle = StyleSecondary
		}

		tag := ""
		tagW := 0
		if strings.EqualFold(f.Entry, m.choiceRecommended) {
			tag = StyleSuccess.Render(" (recommended)")
			tagW = 14
		}
		nameWidth := maxLineW - 2 - tagW
		if nameWidth < 10 {
			nameWidth = 10
		}
		b.WriteString(fmt.Sprintf("  %s%s%s\n", cursor, nameStyle.Render(ansi.Truncate(f.Name, nameWidth, "…")), tag))
	}

	b.WriteString("\n")
	if total > 0 {
		countLine := fmt.Sprintf("Showing %d–%d of %d files", start+1, end, total)
		b.WriteString("  " + StylePrimary.Render(ansi.Truncate(countLine, maxLineW, "…")) + "\n")
	}
	b.WriteString(renderHelp("[↑↓] Navigate (k/j) • [Enter] Apply • [/] Search • [Esc] Cancel", m.termWidth))

	return b.String()
}

// decisionView renders install-now-or-later: install now or later.
func (m progressModel) decisionView() string {
	var b strings.Builder
	maxLineW := m.termWidth - 4
	if maxLineW < 24 {
		maxLineW = 24
	}

	b.WriteString(fmt.Sprintf("  %s\n\n", StyleTitle.Render("Install Font?")))
	b.WriteString(fmt.Sprintf("  %s  %s\n\n",
		StyleDim.Render("Font   :"),
		StyleText.Render(ansi.Truncate(m.decisionAsset, maxLineW-10, "…")),
	))
	b.WriteString("  " + StyleText.Render("The font has finished downloading. Would you like to install it now or later?") + "\n\n")

	now := "   " + StyleText.Render("Install Now")
	later := "   " + StyleText.Render("Later")
	if m.decisionCursor == 0 {
		now = StyleAccent.Render(" ❯ ") + StyleSecondary.Render("Install Now")
	} else {
		later = StyleAccent.Render(" ❯ ") + StyleSecondary.Render("Later")
	}
	b.WriteString(fmt.Sprintf("  %s   %s\n\n", now, later))
	b.WriteString(renderHelp("[←/→] Select • [Enter] Confirm • [Esc] Later • [Y/N]", m.termWidth))

	return b.String()
}
