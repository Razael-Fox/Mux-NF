package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Razael-Fox/Mux-NF/internal/logger"
)

type logViewerModel struct {
	logFile  string
	viewport viewport.Model
	lines    []string
}

func newLogViewerModel(logFile string, width, height int) logViewerModel {
	vp := viewport.New(40, 10)
	m := logViewerModel{
		logFile:  logFile,
		viewport: vp,
	}
	m.setSize(width, height)
	m.reload()
	return m
}

func (m *logViewerModel) setSize(width, height int) {
	if width <= 0 {
		width = 60
	}
	if height <= 0 {
		height = 24
	}
	// Outer indent (4) + StyleLogBox border (2) + StyleLogBox padding (2) = 8 columns
	w := width - 8
	if w < 24 {
		w = 24
	}
	m.viewport.Width = w

	// Header(3) + blank(1) + LogsTitle(1) + blank(1) + LogBoxBorder(2) + blank(1) + Footer(1) = 10 lines
	h := height - 11
	if h < 4 {
		h = 4
	}
	m.viewport.Height = h
	if len(m.lines) > 0 {
		m.renderLines()
	}
}

func (m *logViewerModel) reload() {
	m.lines = logger.Read(m.logFile)
	m.renderLines()
}

func (m *logViewerModel) renderLines() {
	if len(m.lines) == 0 {
		m.viewport.SetContent(StyleDim.Render("No logs found."))
		return
	}

	wrapStyle := lipgloss.NewStyle().Width(m.viewport.Width)
	formatted := make([]string, 0, len(m.lines))
	for _, line := range m.lines {
		for _, wrapped := range strings.Split(wrapStyle.Render(line), "\n") {
			formatted = append(formatted, highlightLogKeywords(wrapped))
		}
	}
	m.viewport.SetContent(strings.Join(formatted, "\n"))
	m.viewport.GotoBottom()
}

// highlightLogKeywords colors only the outcome keyword, leaving the rest of
// the line in plain text color.
func highlightLogKeywords(line string) string {
	kws := []struct {
		word  string
		style lipgloss.Style
	}{
		{"failed", StyleError}, {"error", StyleError},
		{"successfully", StyleSuccess}, {"backed up", StyleSuccess}, {"cleared", StyleSuccess},
	}
	lower := strings.ToLower(line)
	var b strings.Builder
	for i := 0; i < len(line); {
		best, bestWord := -1, ""
		var bestStyle lipgloss.Style
		for _, kw := range kws {
			if j := strings.Index(lower[i:], kw.word); j >= 0 && (best < 0 || j < best) {
				best, bestWord, bestStyle = j, kw.word, kw.style
			}
		}
		if best < 0 {
			b.WriteString(StyleText.Render(line[i:]))
			break
		}
		b.WriteString(StyleText.Render(line[i : i+best]))
		end := i + best
		b.WriteString(bestStyle.Render(line[end : end+len(bestWord)]))
		i = end + len(bestWord)
	}
	return b.String()
}

func (m logViewerModel) Update(msg tea.Msg) (logViewerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, func() tea.Msg { return backMsg{} }
		case "c":
			_ = logger.Clear(m.logFile)
			m.reload()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m logViewerModel) View() string {
	var b strings.Builder

	headerGap := m.viewport.Width - 9
	if headerGap < 2 {
		headerGap = 2
	}
	header := fmt.Sprintf("  %s%s",
		StyleTitle.Render("Logs"),
		strings.Repeat(" ", headerGap),
	)
	b.WriteString(header + "\n\n")

	box := StyleLogBox.Width(m.viewport.Width + 2).Render(m.viewport.View())
	for _, line := range strings.Split(box, "\n") {
		b.WriteString("  " + line + "\n")
	}

	b.WriteString("\n" + renderHelp("[↑↓/PgUp/PgDn] Scroll  •  [C] Clear  •  [Q/Esc] Close", m.viewport.Width+8))
	return b.String()
}
