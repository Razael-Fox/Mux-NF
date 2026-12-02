package tui

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/downloader"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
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

type processEvent struct {
	index     int
	state     itemState
	status    string
	kind      statusKind
	progress  float64
	errMsg    string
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

	// askInstallConfirm enables Penambahan UI #1 (install now / later).
	askInstallConfirm bool
	// askFileChoice enables the Termux font-file picker after the user chooses
	// to install now. Restore-profile batches disable it.
	askFileChoice bool

	extracted []string
	panel     []panelEntry

	// Penambahan UI #1: install-now-or-later confirmation.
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

	go runProcessQueue(ctx, m.cfg, m.fonts, m.choiceCh, m.decisionCh, m.askInstallConfirm, m.askFileChoice, m.ch)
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

func runProcessQueue(ctx context.Context, cfg platform.Config, fonts []github.FontAsset, choiceCh <-chan string, decisionCh <-chan bool, askInstallConfirm, askFileChoice bool, ch chan<- processEvent) {
	defer close(ch)

	for i, font := range fonts {
		if ctx.Err() != nil {
			return
		}

		zipPath := filepath.Join(cfg.CacheDir, font.Name)
		if _, err := os.Stat(zipPath); os.IsNotExist(err) {
			// Fail fast with a clear reason instead of a cryptic I/O error mid-download.
			if msg, bad := diskSpaceFailure(cfg.CacheDir, font.Size); bad {
				logger.Write(cfg.LogFile, fmt.Sprintf("Not enough disk space for %s", font.Name))
				ch <- processEvent{index: i, state: itemFailed, status: msg, kind: statusDiskFull}
				continue
			}
			if msg, bad := memoryPressureFailure(); bad {
				logger.Write(cfg.LogFile, fmt.Sprintf("Low memory, skipping %s", font.Name))
				ch <- processEvent{index: i, state: itemFailed, status: msg, kind: statusMemory}
				continue
			}

			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Downloading...",
				kind:     statusDownloading,
				progress: 0,
			}

			err := downloader.Download(ctx, font.DownloadURL, zipPath, func(_, _ int64, ratio float64) {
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
			if err != nil {
				if ctx.Err() != nil {
					return // cancelled by the user; don't report a spurious failure
				}
				logger.Write(cfg.LogFile, fmt.Sprintf("Failed to download %s: %v", font.Name, err))
				kind, msg := classifyFailure(err)
				ch <- processEvent{
					index:  i,
					state:  itemFailed,
					status: msg,
					kind:   kind,
					errMsg: err.Error(),
				}
				continue
			}
			logger.Write(cfg.LogFile, fmt.Sprintf("Downloaded %s successfully.", font.Name))
		} else {
			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Using cached archive...",
				progress: 1.0,
			}
		}

		if ctx.Err() != nil {
			return
		}

		// Re-check memory right before extraction; archives can decompress far
		// larger than the downloaded zip.
		if msg, bad := memoryPressureFailure(); bad {
			logger.Write(cfg.LogFile, fmt.Sprintf("Low memory before installing %s", font.Name))
			ch <- processEvent{index: i, state: itemFailed, status: msg, kind: statusMemory}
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
				progress:  1.0,
				fontFiles: names,
			}
		}

		// Penambahan UI #1: the font is ready; ask whether to install now or
		// later. No Termux font-file question is asked before this.
		installNow := true
		if askInstallConfirm {
			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Ready to install.",
				progress: 1.0,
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
				progress: 1.0,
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
			progress: 1.0,
		}

		err := installer.InstallSelected(zipPath, entry, cfg, func(name string) {
			ch <- processEvent{
				index:     i,
				state:     itemActive,
				status:    "Extracted " + name,
				progress:  1.0,
				extracted: name,
			}
		})
		if err != nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Failed to install %s: %v", font.Name, err))
			kind, msg := classifyFailure(err)
			ch <- processEvent{
				index:  i,
				state:  itemFailed,
				status: msg,
				kind:   kind,
				errMsg: err.Error(),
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

	ch <- processEvent{
		index:    len(fonts) - 1,
		state:    itemDone,
		status:   "Completed!",
		progress: 1.0,
		allDone:  true,
	}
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

	m.extracted = append(m.extracted, name)
	if len(m.extracted) > maxExtractedLog {
		m.extracted = m.extracted[len(m.extracted)-maxExtractedLog:]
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
			if m.errCount > 0 && m.lastFailure != "" {
				// Keep a clear reason visible instead of hiding it behind "Completed".
				m.statusText = m.lastFailure
				m.statusKind = m.lastFailureKind
			}
			animating := m.statusKind.animates()
			m.glowActive = animating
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

	case tea.KeyMsg:
		if m.deciding {
			return m.handleDecisionKey(msg)
		}
		if m.choosing {
			return m.handleChoiceKey(msg)
		}
		if m.finished && (msg.String() == "enter" || msg.String() == "esc" || msg.String() == " ") {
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
		return m, textinput.Blink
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
	switch key {
	case "esc":
		m.stop()
		m.choosing = false
		m.choiceSearchActive = false
		return m, func() tea.Msg { return backMsg{} }
	case "up", "k":
		if n > 0 {
			m.choiceCursor = (m.choiceCursor - 1 + n) % n
		}
	case "down", "j":
		if n > 0 {
			m.choiceCursor = (m.choiceCursor + 1) % n
		}
	case "pgup":
		if n > 0 {
			m.choiceCursor -= m.choicePageSize()
			if m.choiceCursor < 0 {
				m.choiceCursor = 0
			}
		}
	case "pgdown":
		if n > 0 {
			m.choiceCursor += m.choicePageSize()
			if m.choiceCursor >= n {
				m.choiceCursor = n - 1
			}
		}
	case "enter", " ":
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

// handleDecisionKey handles Penambahan UI #1: install now or later.
func (m progressModel) handleDecisionKey(msg tea.KeyMsg) (progressModel, tea.Cmd) {
	switch msg.String() {
	case "left", "h", "right", "l", "tab", "up", "k", "down", "j":
		m.decisionCursor = 1 - m.decisionCursor
	case "y":
		return m.sendDecision(true)
	case "n":
		return m.sendDecision(false)
	case "enter", " ":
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
	if len(m.panel) < limit {
		return len(m.panel)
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
		} else {
			statusMsg = "All fonts installed successfully!"
			statusStyle = StyleSuccess
			kind = statusInfo
		}
	}
	statusLabel := ansi.Truncate(statusMsg, maxLineW-10, "…")
	statusRendered := statusStyle.Render(statusLabel)
	if m.glowActive && kind.animates() {
		statusRendered = renderStatusText(kind, statusLabel, m.glowFrame)
	}
	b.WriteString(fmt.Sprintf("  %s  %s\n\n",
		StyleDim.Render("Status :"),
		statusRendered,
	))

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

	return b.String()
}

// renderExtractedBox renders the font-file feed in its own container. While an
// archive is being processed, every .ttf/.otf it contains is listed (✓ once
// extracted, · while pending) and the window follows the newest extracted file,
// so longer archives visibly scroll from bottom to top.
func (m progressModel) renderExtractedBox(lines, maxLineW int) string {
	total := len(m.panel)
	done := m.doneCount()

	start := 0
	if total > lines {
		anchor := 0
		for i := range m.panel {
			if m.panel[i].Done {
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
	if done < total {
		titleText = fmt.Sprintf("Font Files · %d/%d extracted", done, total)
		titleStyle = StyleAccent
	}
	title := titleStyle.Render(titleText)

	nameWidth := maxLineW - 6
	if nameWidth < 12 {
		nameWidth = 12
	}

	body := make([]string, 0, end-start)
	for _, entry := range m.panel[start:end] {
		if entry.Done {
			body = append(body, StyleSuccess.Render("✓ ")+StyleText.Render(ansi.Truncate(entry.Name, nameWidth, "…")))
		} else {
			body = append(body, StyleDim.Render("· ")+StyleDim.Render(ansi.Truncate(entry.Name, nameWidth, "…")))
		}
	}

	content := title + "\n" + strings.Join(body, "\n")
	return renderTitledBox(StyleExtractBox, content, m.termWidth, 2)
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
	b.WriteString("  " + StyleDim.Render(ansi.Truncate("[Enter] Apply • [/] Search • [Esc] Cancel", maxLineW, "…")))

	return b.String()
}

// decisionView renders Penambahan UI #1: install now or later.
func (m progressModel) decisionView() string {
	var b strings.Builder
	maxLineW := m.termWidth - 4
	if maxLineW < 24 {
		maxLineW = 24
	}

	b.WriteString(fmt.Sprintf("  %s\n\n", StyleTitle.Render("Install Font?")))
	b.WriteString(fmt.Sprintf("  %s  %s\n\n",
		StyleDim.Render("Font :"),
		StyleText.Render(ansi.Truncate(m.decisionAsset, maxLineW-10, "…")),
	))
	b.WriteString("  " + StyleText.Render("Font selesai didownload. Pasang sekarang atau nanti?") + "\n\n")

	now := "   " + StyleText.Render("Install Now")
	later := "   " + StyleText.Render("Later")
	if m.decisionCursor == 0 {
		now = StyleAccent.Render(" ❯ ") + StyleSecondary.Render("Install Now")
	} else {
		later = StyleAccent.Render(" ❯ ") + StyleSecondary.Render("Later")
	}
	b.WriteString(fmt.Sprintf("  %s   %s\n\n", now, later))
	b.WriteString("  " + StyleDim.Render(ansi.Truncate("[←/→] Select • [Enter] Confirm • [Y/N]", maxLineW, "…")))

	return b.String()
}
