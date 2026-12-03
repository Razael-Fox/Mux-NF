package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type confirmResultMsg struct {
	confirmed bool
}

type confirmModel struct {
	message   string
	yes       bool
	termWidth int
}

func newConfirmModel(message string, termWidth int) confirmModel {
	if termWidth <= 0 {
		termWidth = 60
	}
	return confirmModel{
		message:   message,
		yes:       false,
		termWidth: termWidth,
	}
}

func (m confirmModel) Update(msg tea.Msg) (confirmModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch strings.ToLower(msg.String()) {
		case "left", "right", "h", "l", "tab":
			m.yes = !m.yes
		case "y":
			return m, func() tea.Msg { return confirmResultMsg{confirmed: true} }
		case "n", "esc":
			return m, func() tea.Msg { return confirmResultMsg{confirmed: false} }
		case "enter":
			confirmed := m.yes
			return m, func() tea.Msg { return confirmResultMsg{confirmed: confirmed} }
		}
	}
	return m, nil
}

func (m confirmModel) View() string {
	var b strings.Builder
	w := m.termWidth - 4
	if w < 24 {
		w = 24
	}
	msgRendered := lipgloss.NewStyle().Width(w).Render(StyleWarning.Render(m.message))
	for _, line := range strings.Split(msgRendered, "\n") {
		b.WriteString("  " + line + "\n")
	}
	b.WriteString("\n")

	yesLabel := "   " + StyleText.Render("Yes")
	if m.yes {
		yesLabel = StyleAccent.Render(" ❯ ") + StyleSecondary.Render("Yes")
	}

	noLabel := "   " + StyleText.Render("No")
	if !m.yes {
		noLabel = StyleAccent.Render(" ❯ ") + StyleSecondary.Render("No")
	}

	b.WriteString(fmt.Sprintf("  %s   %s\n\n", yesLabel, noLabel))
	b.WriteString("  " + StyleDim.Render("[←/→] Select  •  [Enter] Confirm  •  [Y/N]"))
	return b.String()
}
