package tui

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	itemFailed
)

type processEvent struct {
	index    int
	state    itemState
	status   string
	progress float64
	errMsg   string
	allDone  bool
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
	cancel     context.CancelFunc
}

func newProgressModel(cfg platform.Config, fonts []github.FontAsset, termWidth, termHeight int) progressModel {
	states := make([]itemState, len(fonts))
	m := progressModel{
		cfg:        cfg,
		fonts:      fonts,
		states:     states,
		statusText: "Preparing...",
		ch:         make(chan processEvent, 64),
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

	go runProcessQueue(ctx, m.cfg, m.fonts, m.ch)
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

func runProcessQueue(ctx context.Context, cfg platform.Config, fonts []github.FontAsset, ch chan<- processEvent) {
	defer close(ch)

	for i, font := range fonts {
		if ctx.Err() != nil {
			return
		}

		zipPath := filepath.Join(cfg.CacheDir, font.Name)
		if _, err := os.Stat(zipPath); os.IsNotExist(err) {
			ch <- processEvent{
				index:    i,
				state:    itemActive,
				status:   "Downloading...",
				progress: 0,
			}

			err := downloader.Download(ctx, font.DownloadURL, zipPath, func(_, _ int64, ratio float64) {
				select {
				case ch <- processEvent{
					index:    i,
					state:    itemActive,
					status:   "Downloading...",
					progress: ratio,
				}:
				default:
				}
			})
			if err != nil {
				logger.Write(cfg.LogFile, fmt.Sprintf("Failed to download %s: %v", font.Name, err))
				ch <- processEvent{
					index:  i,
					state:  itemFailed,
					status: "Download failed",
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

		ch <- processEvent{
			index:    i,
			state:    itemActive,
			status:   "Extracting & installing...",
			progress: 1.0,
		}

		if err := installer.Install(zipPath, cfg); err != nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Failed to install %s: %v", font.Name, err))
			ch <- processEvent{
				index:  i,
				state:  itemFailed,
				status: "Install failed",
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

func (m progressModel) Update(msg tea.Msg) (progressModel, tea.Cmd) {
	switch msg := msg.(type) {
	case progressMsg:
		ev := processEvent(msg)
		if ev.index >= 0 && ev.index < len(m.states) {
			m.currentIdx = ev.index
			m.states[ev.index] = ev.state
			if ev.state == itemFailed {
				m.errCount++
			}
		}
		m.statusText = ev.status
		m.progress = ev.progress

		if ev.allDone {
			m.finished = true
			return m, tea.Tick(1500*time.Millisecond, func(time.Time) tea.Msg {
				return finishProcessingMsg{}
			})
		}
		return m, waitForProcessEvent(m.ch)

	case tea.KeyMsg:
		if m.finished && (msg.String() == "enter" || msg.String() == "esc" || msg.String() == " ") {
			return m, func() tea.Msg { return finishProcessingMsg{} }
		}
		if msg.String() == "esc" {
			m.stop()
			return m, func() tea.Msg { return backToMenuMsg{} }
		}
	}
	return m, nil
}

func (m progressModel) View() string {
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
	statusStyle := StyleWarning
	if m.finished {
		if m.errCount > 0 {
			statusMsg = fmt.Sprintf("Completed with %d error(s)", m.errCount)
		} else {
			statusMsg = "All fonts installed successfully!"
			statusStyle = StyleSuccess
		}
	}
	b.WriteString(fmt.Sprintf("  %s  %s\n\n",
		StyleDim.Render("Status :"),
		statusStyle.Render(ansi.Truncate(statusMsg, maxLineW-10, "…")),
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

	// Window the queue list if many fonts are queued so we fit cleanly inside termHeight.
	maxItems := m.termHeight - 15
	if m.cfg.Platform == platform.Termux && total > 1 {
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

	if m.cfg.Platform == platform.Termux && total > 1 {
		noteText := StyleWarning.Render("Note: On Termux, only one font is active at a time. All selected fonts are cached, and the last one is activated.")
		b.WriteString("\n" + renderWrappedBox(StyleNoteBox, noteText, m.termWidth, 2))
	}

	return b.String()
}
