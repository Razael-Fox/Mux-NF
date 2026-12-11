package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type MenuAction string

const (
	ActionInstall MenuAction = "install"
	ActionSwitch  MenuAction = "switch"
	ActionLogs    MenuAction = "logs"
	ActionBackup  MenuAction = "backup"
	ActionRestore MenuAction = "restore"
	ActionImport  MenuAction = "import"
	ActionClear   MenuAction = "clear"
	ActionUpdate  MenuAction = "update"
	ActionExit    MenuAction = "exit"
)

type menuOption struct {
	label  string
	action MenuAction
}

type menuSelectedMsg struct {
	action MenuAction
}

type menuModel struct {
	options []menuOption
	cursor  int
}

func newMenuModel() menuModel {
	return menuModel{
		options: []menuOption{
			{label: "Install New Fonts", action: ActionInstall},
			{label: "Switch Active Font", action: ActionSwitch},
			{label: "View Logs", action: ActionLogs},
			{label: "Backup Profile", action: ActionBackup},
			{label: "Restore Profile", action: ActionRestore},
			{label: "Import Backup", action: ActionImport},
			{label: "Clear Cache", action: ActionClear},
			{label: "Check for Updates", action: ActionUpdate},
			{label: "Exit", action: ActionExit},
		},
	}
}

func (m menuModel) Update(msg tea.Msg) (menuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.options) - 1
			}
		case "down", "j":
			if m.cursor < len(m.options)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		case "enter":
			action := m.options[m.cursor].action
			return m, func() tea.Msg {
				return menuSelectedMsg{action: action}
			}
		}
	}
	return m, nil
}

func (m menuModel) View() string {
	var b strings.Builder
	b.WriteString("  " + StyleTitle.Render("Main Menu") + "\n\n")

	for i, opt := range m.options {
		if i == m.cursor {
			b.WriteString(fmt.Sprintf("  %s  %s\n",
				StyleAccent.Render("❯"),
				StyleSecondary.Render(opt.label),
			))
		} else {
			b.WriteString(fmt.Sprintf("     %s\n", StyleText.Render(opt.label)))
		}
	}

	b.WriteString("\n  " + StyleDim.Render("[↑↓] Navigate  •  [Enter] Select"))
	return b.String()
}
