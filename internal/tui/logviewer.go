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
		lower := strings.ToLower(line)
		var styled string
		switch {
		case strings.Contains(lower, "failed") || strings.Contains(lower, "error"):
			styled = StyleError.Render(wrapStyle.Render(line))
		case strings.Contains(lower, "successfully") || strings.Contains(lower, "backed up") || strings.Contains(lower, "cleared"):
			styled = StyleSuccess.Render(wrapStyle.Render(line))
		default:
			styled = StyleText.Render(wrapStyle.Render(line))
		}
		formatted = append(formatted, styled)
	}
	m.viewport.SetContent(strings.Join(formatted, "\n"))
	m.viewport.GotoBottom()
}

func (m logViewerModel) Update(msg tea.Msg) (logViewerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, func() tea.Msg { return backToMenuMsg{} }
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
	header := fmt.Sprintf("  %s%s%s",
		StyleTitle.Render("Logs"),
		strings.Repeat(" ", headerGap),
		StyleDim.Render("[Q] Close"),
	)
	b.WriteString(header + "\n\n")

	box := StyleLogBox.Width(m.viewport.Width + 2).Render(m.viewport.View())
	for _, line := range strings.Split(box, "\n") {
		b.WriteString("  " + line + "\n")
	}

	b.WriteString("\n  " + StyleDim.Render("↑↓ Scroll  •  [C] Clear  •  [Q/Esc] Close"))
	return b.String()
}
