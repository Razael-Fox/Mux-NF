package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/github"
)

type fontsConfirmedMsg struct {
	fonts []github.FontAsset
}

type fontListModel struct {
	title       string
	allFonts    []github.FontAsset
	filtered    []github.FontAsset
	selected    map[string]bool
	multiSelect bool
	// active marks cached archives whose font is currently applied (Termux).
	active     map[string]bool
	cursor     int
	offset     int
	windowSize int
	termWidth  int
	search     textinput.Model
	// searchActive controls whether the search component is shown/focused.
	// Hidden by default; reveal with the "/" keybind (search keybind).
	searchActive bool
}

func newFontListModel(title string, fonts []github.FontAsset, multiSelect bool, termWidth, termHeight int) fontListModel {
	ti := textinput.New()
	ti.Placeholder = "type to filter..."
	ti.Prompt = ""
	ti.TextStyle = StyleText
	ti.PlaceholderStyle = StyleDim

	m := fontListModel{
		title:       title,
		allFonts:    fonts,
		filtered:    fonts,
		selected:    make(map[string]bool),
		multiSelect: multiSelect,
		search:      ti,
	}
	m.setSize(termWidth, termHeight)
	return m
}

func (m *fontListModel) setSize(termWidth, termHeight int) {
	if termWidth <= 0 {
		termWidth = 60
	}
	if termHeight <= 0 {
		termHeight = 24
	}
	m.termWidth = termWidth

	searchInner := termWidth - 8 // 2 indent + 2 border + 2 padding + 2 right margin
	if searchInner < 20 {
		searchInner = 20
	}
	if searchInner > 60 {
		searchInner = 60
	}
	inputW := searchInner - 10
	if inputW < 8 {
		inputW = 8
	}
	m.search.Width = inputW

	// Header(3) + blank(1) + Title(1) + blank(1) + SearchBox(3) + blank(1) + Footer(4) = 14 lines
	// (footer may wrap to two lines; it is never truncated).
	avail := termHeight - 14
	if avail < 4 {
		avail = 4
	}
	m.windowSize = avail
	m.clampScroll()
}

func (m *fontListModel) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.search.Value()))
	if q == "" {
		m.filtered = m.allFonts
	} else {
		out := make([]github.FontAsset, 0, len(m.allFonts))
		for _, f := range m.allFonts {
			if strings.Contains(strings.ToLower(f.Name), q) {
				out = append(out, f)
			}
		}
		m.filtered = out
	}
	m.cursor = 0
	m.offset = 0
}

func (m *fontListModel) clampScroll() {
	n := len(m.filtered)
	if n == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	} else if m.cursor >= m.offset+m.windowSize {
		m.offset = m.cursor - m.windowSize + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m fontListModel) Init() tea.Cmd {
	return blinkCmd()
}

func (m fontListModel) Update(msg tea.Msg) (fontListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()

		// Search keybind "/": reveal/focus the hidden search component.
		if key == "/" && !m.searchActive {
			m.searchActive = true
			m.search.Focus()
			return m, blinkCmd()
		}

		// Esc while searching closes search + clears filter; Esc otherwise goes back.
		if key == "esc" && m.searchActive {
			m.searchActive = false
			m.search.Blur()
			m.search.SetValue("")
			m.applyFilter()
			return m, nil
		}

		// While searching, j/k and Home/End type/move in the field instead
		// of navigating the list.
		if m.searchActive && (key == "k" || key == "j" || key == "home" || key == "end") {
			return m.updateSearch(msg)
		}

		switch {
		case isEsc(msg):
			return m, func() tea.Msg { return backMsg{} }

		case isUp(msg):
			n := len(m.filtered)
			if n > 0 {
				if m.cursor > 0 {
					m.cursor--
				} else {
					m.cursor = n - 1
				}
				m.clampScroll()
			}
			return m, nil

		case isDown(msg):
			n := len(m.filtered)
			if n > 0 {
				if m.cursor < n-1 {
					m.cursor++
				} else {
					m.cursor = 0
				}
				m.clampScroll()
			}
			return m, nil

		case isHome(msg):
			if len(m.filtered) > 0 {
				m.cursor = 0
				m.clampScroll()
			}
			return m, nil

		case isEnd(msg):
			if n := len(m.filtered); n > 0 {
				m.cursor = n - 1
				m.clampScroll()
			}
			return m, nil

		case key == "pgup":
			if len(m.filtered) > 0 {
				m.cursor -= m.windowSize
				if m.cursor < 0 {
					m.cursor = 0
				}
				m.clampScroll()
			}
			return m, nil

		case key == "pgdown":
			if n := len(m.filtered); n > 0 {
				m.cursor += m.windowSize
				if m.cursor >= n {
					m.cursor = n - 1
				}
				m.clampScroll()
			}
			return m, nil

		case key == " ":
			if m.multiSelect && len(m.filtered) > 0 {
				name := m.filtered[m.cursor].Name
				if m.selected[name] {
					delete(m.selected, name)
				} else {
					m.selected[name] = true
				}
				return m, nil
			}

		case isEnter(msg):
			if m.multiSelect {
				chosen := make([]github.FontAsset, 0, len(m.selected))
				for _, f := range m.allFonts {
					if m.selected[f.Name] {
						chosen = append(chosen, f)
					}
				}
				// Nothing was marked with Space: install the highlighted font
				// so a single font can be downloaded with one Enter.
				if len(chosen) == 0 && len(m.filtered) > 0 {
					chosen = append(chosen, m.filtered[m.cursor])
				}
				if len(chosen) == 0 {
					return m, nil
				}
				return m, func() tea.Msg { return fontsConfirmedMsg{fonts: chosen} }
			}
			if len(m.filtered) > 0 {
				chosen := []github.FontAsset{m.filtered[m.cursor]}
				return m, func() tea.Msg { return fontsConfirmedMsg{fonts: chosen} }
			}
			return m, nil
		}
	}

	// When search is revealed, route typing into it normally.
	if m.searchActive {
		return m.updateSearch(msg)
	}
	return m, nil
}

// updateSearch feeds a keystroke to the search field and re-filters when
// the query text changes.
func (m fontListModel) updateSearch(msg tea.Msg) (fontListModel, tea.Cmd) {
	prevVal := m.search.Value()
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	if m.search.Value() != prevVal {
		m.applyFilter()
	}
	return m, cmd
}

func (m fontListModel) View() string {
	var b strings.Builder
	maxLineW := m.termWidth - 4
	if maxLineW < 24 {
		maxLineW = 24
	}

	b.WriteString("  " + StyleTitle.Render(ansi.Truncate(m.title, maxLineW, "…")) + "\n\n")

	// Search component is hidden by default; reveal with "/".
	if m.searchActive {
		searchW := m.termWidth - 6
		if searchW < 24 {
			searchW = 24
		}
		if searchW > 64 {
			searchW = 64
		}
		searchContent := StyleSecondary.Render("Search: ") + m.search.View()
		searchBox := StyleSearchBox.Width(searchW).Render(searchContent)
		for _, line := range strings.Split(searchBox, "\n") {
			b.WriteString("  " + line + "\n")
		}
		b.WriteString("\n")
	}

	total := len(m.filtered)
	if total == 0 {
		b.WriteString("  " + StyleError.Render("No matching fonts found.") + "\n")
		for i := 1; i < m.windowSize; i++ {
			b.WriteString("\n")
		}
	} else {
		end := m.offset + m.windowSize
		if end > total {
			end = total
		}
		visible := m.filtered[m.offset:end]
		for i, font := range visible {
			actualIdx := m.offset + i
			isHighlighted := actualIdx == m.cursor
			isSelected := m.selected[font.Name]

			cursor := "  "
			if isHighlighted {
				cursor = StyleAccent.Render("❯ ")
			}

			check := ""
			checkW := 0
			if m.multiSelect {
				checkW = 2
				if isSelected {
					check = StyleSecondary.Render("● ")
				} else {
					check = StyleDim.Render("○ ")
				}
			}

			nameStyle := StyleText
			if font.IsCached {
				nameStyle = StyleSuccess
			}
			if isHighlighted {
				nameStyle = lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true)
			}

			cachedTag := ""
			cachedW := 0
			if font.IsCached {
				cachedTag = StyleSuccess.Render(" ✓")
				cachedW = 2
			}

			// Termux: mark the archive matching the currently applied font.
			activeTag := ""
			activeW := 0
			if m.active[font.Name] {
				activeTag = StyleSuccess.Render(" ★ active")
				activeW = 9
			}

			availName := maxLineW - 2 - checkW - cachedW - activeW
			if availName < 8 {
				availName = 8
			}
			displayName := ansi.Truncate(font.Name, availName, "…")

			b.WriteString(fmt.Sprintf("  %s%s%s%s%s\n", cursor, check, nameStyle.Render(displayName), activeTag, cachedTag))
		}
		for i := len(visible); i < m.windowSize; i++ {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	if total > 0 {
		end := m.offset + m.windowSize
		if end > total {
			end = total
		}
		countLine := fmt.Sprintf("Showing %d–%d of %d results", m.offset+1, end, total)
		if m.multiSelect && len(m.selected) > 0 {
			countLine += fmt.Sprintf(" • %d selected", len(m.selected))
		}
		b.WriteString("  " + StylePrimary.Render(ansi.Truncate(countLine, maxLineW, "…")) + "\n")
	}

	helpText := "[↑↓] Navigate (k/j) • [Enter] Select • [/] Search • [Esc] Back"
	if len(m.active) > 0 {
		helpText += " • [★] Active font"
	}
	if m.multiSelect {
		if len(m.selected) > 0 {
			helpText = fmt.Sprintf("[↑↓] Navigate (k/j) • [Space] Toggle • [Enter] Install %d • [/] Search • [Esc] Back", len(m.selected))
		} else {
			helpText = "[↑↓] Navigate (k/j) • [Enter] Install • [Space] Mark • [/] Search • [Esc] Back"
		}
	}
	// Wrap (don't truncate) so no navigation key is ever cut off.
	b.WriteString(renderHelp(helpText, m.termWidth) + "\n")

	return b.String()
}
