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
	ActionPatch   MenuAction = "patch"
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
	width   int
}

func newMenuModel() menuModel {
	return menuModel{
		width: 80,
		options: []menuOption{
			{label: "Install New Fonts", action: ActionInstall},
			{label: "Switch Active Font", action: ActionSwitch},
			{label: "Patch Font (Nerd Fonts)", action: ActionPatch},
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
		switch {
		case isUp(msg):
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.options) - 1
			}
		case isDown(msg):
			if m.cursor < len(m.options)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		case isHome(msg):
			m.cursor = 0
		case isEnd(msg):
			m.cursor = len(m.options) - 1
		case msg.String() == "q":
			return m, func() tea.Msg { return menuSelectedMsg{action: ActionExit} }
		case isEnter(msg):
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

	w := m.width
	if w <= 0 {
		w = 80
	}
	b.WriteString("\n" + renderHelp("[↑↓] Navigate (j/k)  •  [Enter] Select  •  [Q] Quit", w))
	return b.String()
}
