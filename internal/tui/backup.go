package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/backup"
	"github.com/Razael-Fox/Mux-NF/internal/config"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/logger"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// profileFlowMode selects the export or import journey inside the shared flow.
type profileFlowMode int

const (
	flowBackup profileFlowMode = iota
	flowImport
)

type flowStep int

const (
	stepPick flowStep = iota
	stepPath
	stepFolder
	stepConfirm
	stepWorking
	stepResult
)

// faceRow is one selectable face, from the cache (backup) or a manifest (import).
type faceRow struct {
	name       string
	archive    string
	entry      string
	storedPath string
	sha256     string
	size       uint64
	active     bool
}

type backupExportedMsg struct {
	path  string
	count int
	err   error
}

type backupImportedMsg struct {
	res backup.ImportResult
	err error
}

type activeFaceDetectedMsg struct {
	face string
}

// profileMarqueeTickMsg advances the highlighted row's horizontal scroll.
type profileMarqueeTickMsg struct{}

func profileMarqueeTick() tea.Cmd {
	if reducedMotion() {
		return nil
	}
	return tea.Tick(resultTickInterval, func(time.Time) tea.Msg { return profileMarqueeTickMsg{} })
}

// profileFlowModel implements Backup Profile and Import Backup as one model with
// internal steps: pick faces, choose a folder (backup), confirm, work, result.
type profileFlowModel struct {
	mode    profileFlowMode
	step    flowStep
	cfg     platform.Config
	version string
	width   int
	height  int

	rows     []faceRow
	filtered []int
	selected map[string]bool
	cursor   int
	offset   int

	backupPath string
	activeFace string
	verify     bool

	pathInput   textinput.Model
	folderInput textinput.Model
	search      textinput.Model
	searchOn    bool

	// Path completion for the folder and backup-file inputs.
	suggestions   []string
	suggestCursor int

	spinner spinner.Model
	status  string
	errMsg  string

	// marquee scrolls only the highlighted row, and only while its text is
	// actually truncated.
	marqueeFrame   int
	marqueeActive  bool
	marqueeRunning bool

	resultTitle  string
	resultDetail []string
}

func newProfileFlow(mode profileFlowMode, cfg platform.Config, version string, width, height int) profileFlowModel {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = StyleSecondary

	pi := textinput.New()
	pi.Prompt = ""
	pi.TextStyle = StyleText
	pi.PlaceholderStyle = StyleDim
	pi.Placeholder = "/sdcard/Download/mux-nf-backup/mux-nf-backup-20261209-1245.zip"

	fi := textinput.New()
	fi.Prompt = ""
	fi.TextStyle = StyleText
	fi.PlaceholderStyle = StyleDim
	fi.Placeholder = "/sdcard/Download/mux-nf-backup"

	si := textinput.New()
	si.Prompt = ""
	si.TextStyle = StyleText
	si.PlaceholderStyle = StyleDim
	si.Placeholder = "type to filter..."

	m := profileFlowModel{
		mode:        mode,
		step:        stepPick,
		cfg:         cfg,
		version:     version,
		selected:    make(map[string]bool),
		pathInput:   pi,
		folderInput: fi,
		search:      si,
		spinner:     sp,
	}
	if mode == flowImport {
		m.step = stepPath
		// The path field is the first thing on screen, so it takes focus;
		// bubbles' textinput ignores keys while blurred.
		m.pathInput.Focus()
	}
	m.setSize(width, height)

	// Prefill remembered values from the profile.
	if conf, err := config.Load(cfg.ConfigFile); err == nil && conf != nil {
		m.verify = conf.VerifyHash
		m.folderInput.SetValue(conf.LastBackupDir)
		if conf.ActiveFont != nil {
			m.activeFace = conf.ActiveFont.Face
		}
	}
	return m
}

func (m *profileFlowModel) setSize(width, height int) {
	if width <= 0 {
		width = 60
	}
	if height <= 0 {
		height = 24
	}
	m.width, m.height = width, height
	inner := width - 8
	if inner < 16 {
		inner = 16
	}
	m.pathInput.Width = inner
	m.folderInput.Width = inner
	m.search.Width = inner
}

func (m profileFlowModel) Init() tea.Cmd {
	return nil
}

// loadFaces reads the backup zip's manifest (import) or the cache (backup).
func (m *profileFlowModel) loadFaces() {
	m.rows = nil
	m.cursor, m.offset = 0, 0
	m.errMsg = ""
	switch m.mode {
	case flowBackup:
		faces, err := backup.ScanCache(m.cfg.CacheDir)
		if err != nil {
			m.errMsg = err.Error()
		}
		for _, f := range faces {
			m.rows = append(m.rows, faceRow{
				name: f.Name, archive: f.Archive, entry: f.Entry, size: f.Size,
				active: f.Name == m.activeFace,
			})
		}
	case flowImport:
		manifest, err := backup.ReadManifest(m.pathInput.Value())
		if err != nil {
			m.errMsg = err.Error()
			return
		}
		m.activeFace = manifest.ActiveFace
		for _, f := range manifest.Faces {
			m.rows = append(m.rows, faceRow{
				name: f.Face, archive: f.Archive, storedPath: f.Path, sha256: f.SHA256, size: f.Size,
				active: f.Face == manifest.ActiveFace,
			})
			m.selected[f.Face] = true // import starts with everything selected
		}
	}
	m.applyFilter()
	m.step = stepPick
}

func (m *profileFlowModel) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.search.Value()))
	m.filtered = m.filtered[:0]
	for i, row := range m.rows {
		if q == "" || strings.Contains(strings.ToLower(row.name), q) || strings.Contains(strings.ToLower(row.archive), q) {
			m.filtered = append(m.filtered, i)
		}
	}
	m.cursor, m.offset = 0, 0
	m.clamp()
}

func (m *profileFlowModel) clamp() {
	n := len(m.filtered)
	if n == 0 {
		m.cursor, m.offset = 0, 0
		return
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	window := m.windowSize()
	if m.cursor < m.offset {
		m.offset = m.cursor
	} else if m.cursor >= m.offset+window {
		m.offset = m.cursor - window + 1
	}
}

func (m profileFlowModel) windowSize() int {
	n := m.height - 12
	if n < 3 {
		n = 3
	}
	return n
}

func (m *profileFlowModel) selectedRows() []faceRow {
	var out []faceRow
	for _, row := range m.rows {
		if m.selected[row.name] {
			out = append(out, row)
		}
	}
	return out
}

func (m profileFlowModel) selectedSize() uint64 {
	var total uint64
	for _, row := range m.rows {
		if m.selected[row.name] {
			total += row.size
		}
	}
	return total
}

func (m profileFlowModel) Update(msg tea.Msg) (profileFlowModel, tea.Cmd) {
	switch msg := msg.(type) {
	case activeFaceDetectedMsg:
		if msg.face == "" {
			return m, nil
		}
		m.activeFace = msg.face
		for i := range m.rows {
			m.rows[i].active = m.rows[i].name == msg.face
		}
		return m, nil

	case backupExportedMsg:
		if msg.err != nil {
			m.step = stepResult
			m.resultTitle = "✗ Backup failed"
			m.resultDetail = []string{msg.err.Error()}
			return m, nil
		}
		m.step = stepResult
		m.resultTitle = "✓ Backup exported"
		m.resultDetail = []string{
			fmt.Sprintf("Faces  : %d %s, %s", msg.count, plural(msg.count, "face", "faces"), humanSizeTUI(m.selectedSize())),
			"File   : " + msg.path,
			"Active : saved in profile.",
		}
		return m, nil

	case backupImportedMsg:
		if msg.err != nil {
			m.step = stepResult
			m.resultTitle = "✗ Import failed"
			m.resultDetail = []string{msg.err.Error()}
			return m, nil
		}
		m.step = stepResult
		m.resultTitle = "✓ Backup imported"
		m.resultDetail = []string{fmt.Sprintf("Faces  : %d %s restored.", len(msg.res.Applied), plural(len(msg.res.Applied), "face", "faces"))}
		if msg.res.ActiveApplied != "" {
			m.resultDetail = append(m.resultDetail, "Active : "+msg.res.ActiveApplied+" applied")
		}
		return m, nil

	case profileMarqueeTickMsg:
		if !m.marqueeActive {
			m.marqueeRunning = false
			return m, nil
		}
		m.marqueeFrame++
		return m, profileMarqueeTick()

	case spinner.TickMsg:
		if m.step == stepWorking {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m profileFlowModel) handleKey(msg tea.KeyMsg) (profileFlowModel, tea.Cmd) {
	key := msg.String()

	switch m.step {
	case stepPick:
		if m.searchOn {
			if key == "esc" {
				m.searchOn = false
				m.search.Blur()
				m.search.SetValue("")
				m.applyFilter()
				return m, nil
			}
			if key == "enter" {
				m.searchOn = false
				m.search.Blur()
				return m, nil
			}
			prev := m.search.Value()
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			if m.search.Value() != prev {
				m.applyFilter()
				return m, tea.Batch(cmd, m.ensureMarquee())
			}
			return m, cmd
		}
		switch {
		case key == "/":
			m.searchOn = true
			m.search.Focus()
			return m, blinkCmd()
		case isEsc(msg):
			// A confirmed search filter is cancelled first; selections stay.
			if strings.TrimSpace(m.search.Value()) != "" {
				m.search.SetValue("")
				m.applyFilter()
				return m, m.ensureMarquee()
			}
			return m, func() tea.Msg { return backMsg{} }
		case isUp(msg):
			m.cursor--
			m.clamp()
			return m, m.ensureMarquee()
		case isDown(msg):
			m.cursor++
			m.clamp()
			return m, m.ensureMarquee()
		case key == "pgup":
			m.cursor -= m.windowSize()
			m.clamp()
			return m, m.ensureMarquee()
		case key == "pgdown":
			m.cursor += m.windowSize()
			m.clamp()
			return m, m.ensureMarquee()
		case isHome(msg):
			m.cursor = 0
			m.clamp()
			return m, m.ensureMarquee()
		case isEnd(msg):
			m.cursor = len(m.filtered) - 1
			m.clamp()
			return m, m.ensureMarquee()
		case key == " ":
			if len(m.filtered) > 0 {
				name := m.rows[m.filtered[m.cursor]].name
				if m.selected[name] {
					delete(m.selected, name)
				} else {
					m.selected[name] = true
				}
			}
		case key == "a" || key == "A":
			// Toggle-select every face in the current filter.
			allSelected := len(m.filtered) > 0
			for _, idx := range m.filtered {
				if !m.selected[m.rows[idx].name] {
					allSelected = false
					break
				}
			}
			for _, idx := range m.filtered {
				name := m.rows[idx].name
				if allSelected {
					delete(m.selected, name)
				} else {
					m.selected[name] = true
				}
			}
		case isEnter(msg):
			if len(m.selected) == 0 {
				m.errMsg = "Select at least one face to back up."
				if m.mode == flowImport {
					m.errMsg = "Select at least one face to import."
				}
				return m, nil
			}
			m.errMsg = ""
			m.marqueeActive = false
			if m.mode == flowBackup {
				m.step = stepFolder
				m.folderInput.Focus()
				m.refreshSuggestions()
				return m, blinkCmd()
			}
			m.step = stepConfirm
		}
		return m, nil

	case stepPath:
		switch key {
		case "up":
			m.moveSuggestion(-1)
			return m, nil
		case "down":
			m.moveSuggestion(1)
			return m, nil
		case "tab":
			m.acceptSuggestion()
			return m, nil
		}
		if key == "esc" {
			return m, func() tea.Msg { return backMsg{} }
		}
		if key == "enter" {
			if _, err := os.Stat(m.pathInput.Value()); err != nil {
				m.errMsg = "No backup found at that path. Check the file name and try again."
				return m, nil
			}
			m.loadFaces()
			if m.errMsg != "" {
				m.errMsg = "This file is not a Mux-NF backup. Choose a backup zip."
				m.step = stepPath
				return m, nil
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.pathInput, cmd = m.pathInput.Update(msg)
		m.refreshSuggestions()
		return m, cmd

	case stepFolder:
		switch key {
		case "up":
			m.moveSuggestion(-1)
			return m, nil
		case "down":
			m.moveSuggestion(1)
			return m, nil
		case "tab":
			m.acceptSuggestion()
			return m, nil
		}
		if key == "esc" {
			m.step = stepPick
			m.suggestions = nil
			return m, nil
		}
		if key == "enter" {
			dir := expandHome(strings.TrimSpace(m.folderInput.Value()))
			if dir == "" {
				m.errMsg = "Enter a folder path."
				return m, nil
			}
			if err := checkWritable(dir); err != nil {
				m.errMsg = fmt.Sprintf("Cannot write to %s. Choose another folder.", dir)
				return m, nil
			}
			m.folderInput.SetValue(dir)
			m.errMsg = ""
			m.step = stepConfirm
			return m, nil
		}
		var cmd tea.Cmd
		m.folderInput, cmd = m.folderInput.Update(msg)
		m.refreshSuggestions()
		return m, cmd

	case stepConfirm:
		switch key {
		case "esc":
			if m.mode == flowBackup {
				m.step = stepPick
			} else {
				m.step = stepPick
			}
		case "enter":
			m.step = stepWorking
			m.errMsg = ""
			m.status = "Exporting..."
			if m.mode == flowImport {
				m.status = "Importing..."
			}
			if m.mode == flowBackup {
				return m, tea.Batch(spinnerTickCmd(m.spinner), m.exportCmd())
			}
			return m, tea.Batch(spinnerTickCmd(m.spinner), m.importCmd())
		}
		return m, nil

	case stepResult:
		if key == "enter" || key == "esc" {
			return m, func() tea.Msg { return profileFlowDoneMsg{} }
		}
	}

	return m, nil
}

// completePaths lists filesystem entries that extend input: directories always,
// and .zip files for the import picker. Hidden entries appear only when the
// typed prefix starts with a dot.
func completePaths(input string, dirsOnly bool) []string {
	raw := expandHome(input)
	dir, prefix := filepath.Split(raw)
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	lower := strings.ToLower(prefix)
	var out []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".") {
			continue
		}
		if lower != "" && !strings.HasPrefix(strings.ToLower(name), lower) {
			continue
		}
		switch {
		case entry.IsDir():
			out = append(out, filepath.Join(dir, name)+string(filepath.Separator))
		case !dirsOnly && strings.EqualFold(filepath.Ext(name), ".zip"):
			out = append(out, filepath.Join(dir, name))
		}
	}
	sort.Strings(out)
	return out
}

// refreshSuggestions recomputes completion for the active input. An empty
// input suggests nothing: the placeholder is not a path, and completing it
// against the process directory would offer unrelated project folders.
func (m *profileFlowModel) refreshSuggestions() {
	var input string
	var dirsOnly bool
	switch m.step {
	case stepPath:
		input, dirsOnly = m.pathInput.Value(), false
	case stepFolder:
		input, dirsOnly = m.folderInput.Value(), true
	}
	if strings.TrimSpace(input) == "" {
		m.suggestions = nil
		m.suggestCursor = 0
		return
	}
	m.suggestions = completePaths(input, dirsOnly)
	if m.suggestCursor >= len(m.suggestions) {
		m.suggestCursor = 0
	}
}

// acceptSuggestion writes the highlighted completion into the input.
func (m *profileFlowModel) acceptSuggestion() {
	if len(m.suggestions) == 0 || m.suggestCursor >= len(m.suggestions) {
		return
	}
	s := m.suggestions[m.suggestCursor]
	if m.step == stepPath {
		m.pathInput.SetValue(s)
		m.pathInput.CursorEnd()
	} else {
		m.folderInput.SetValue(s)
		m.folderInput.CursorEnd()
	}
	m.refreshSuggestions()
}

// moveSuggestion clamps the highlighted completion.
func (m *profileFlowModel) moveSuggestion(delta int) {
	if len(m.suggestions) == 0 {
		return
	}
	m.suggestCursor += delta
	if m.suggestCursor < 0 {
		m.suggestCursor = 0
	}
	if m.suggestCursor >= len(m.suggestions) {
		m.suggestCursor = len(m.suggestions) - 1
	}
}

// suggestionsView renders a small window around the highlighted completion.
func (m profileFlowModel) suggestionsView() string {
	const window = 6
	if len(m.suggestions) == 0 {
		return ""
	}
	start := 0
	if m.suggestCursor >= window {
		start = m.suggestCursor - window + 1
	}
	end := start + window
	if end > len(m.suggestions) {
		end = len(m.suggestions)
	}
	var b strings.Builder
	for i := start; i < end; i++ {
		cursor := "  "
		if i == m.suggestCursor {
			cursor = StyleAccent.Render("❯ ")
		}
		style := StyleText
		if strings.HasSuffix(m.suggestions[i], string(filepath.Separator)) {
			style = StyleSecondary
		}
		label := ansi.Truncate(m.suggestions[i], maxW(m.width-6, 16), "…")
		b.WriteString("  " + cursor + style.Render(label) + "\n")
	}
	return b.String()
}

// expandHome lets the folder field accept ~ and ~/path.
func expandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

func checkWritable(dir string) error {
	if dir == "" {
		return os.ErrInvalid
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".mux-nf-*")
	if err != nil {
		return err
	}
	name := f.Name()
	f.Close()
	return os.Remove(name)
}

// exportCmd copies faces and refreshes the profile so Restore Profile keeps
// working from config.json.
func (m profileFlowModel) exportCmd() tea.Cmd {
	cfg, rows := m.cfg, m.rows
	active, dest, version := m.activeFace, strings.TrimSpace(m.folderInput.Value()), m.version
	selected := m.selectedRows()
	return func() tea.Msg {
		faces := make([]backup.Face, 0, len(selected))
		for _, row := range selected {
			faces = append(faces, backup.Face{Archive: row.archive, Entry: row.entry, Name: row.name, Size: row.size})
		}
		zipPath, err := backup.Export(cfg.CacheDir, dest, faces, active, version, string(cfg.Platform))
		if err != nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Backup export failed: %v", err))
			return backupExportedMsg{err: err}
		}
		saveExportedProfile(cfg, rows, active, dest)
		logger.Write(cfg.LogFile, fmt.Sprintf("Exported %d faces to %s.", len(faces), zipPath))
		return backupExportedMsg{path: zipPath, count: len(faces)}
	}
}

func saveExportedProfile(cfg platform.Config, rows []faceRow, active, dest string) {
	conf, err := config.Load(cfg.ConfigFile)
	if err != nil || conf == nil {
		conf = &config.AppConfig{}
	}
	seen := make(map[string]bool)
	conf.CachedFonts = nil
	for _, row := range rows {
		if !seen[row.archive] {
			conf.CachedFonts = append(conf.CachedFonts, row.archive)
			seen[row.archive] = true
		}
	}
	// Keep the full active-font record (archive + hash) when it is unchanged;
	// Restore Profile needs it. Re-detect it only when the applied face moved.
	if active != "" && (conf.ActiveFont == nil || conf.ActiveFont.Face != active) {
		if archive, face, hash, ok := installer.FindActiveFont(cfg, cfg.CacheDir, conf.CachedFonts); ok {
			conf.ActiveFont = &config.ActiveFont{Archive: archive, Face: face, Hash: hash}
		} else {
			conf.ActiveFont = &config.ActiveFont{Face: active}
		}
	}
	conf.LastBackupDir = dest
	if err := config.Save(cfg.ConfigFile, *conf); err != nil {
		logger.Write(cfg.LogFile, fmt.Sprintf("Could not save backup folder: %v", err))
	}
}

func (m profileFlowModel) importCmd() tea.Cmd {
	file, cfg, verify := m.pathInput.Value(), m.cfg, m.verify
	selected := make([]string, 0, len(m.selected))
	for _, row := range m.rows {
		if m.selected[row.name] {
			selected = append(selected, row.name)
		}
	}
	return func() tea.Msg {
		res, err := backup.Import(file, selected, cfg, verify)
		if err == nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Imported %d faces from %s.", len(res.Applied), file))
		}
		return backupImportedMsg{res: res, err: err}
	}
}

// detectActiveFaceCmd resolves the applied face off the UI thread.
func detectActiveFaceCmd(cfg platform.Config, archives []string) tea.Cmd {
	return func() tea.Msg {
		_, face, _, ok := installer.FindActiveFont(cfg, cfg.CacheDir, archives)
		if !ok {
			return activeFaceDetectedMsg{}
		}
		return activeFaceDetectedMsg{face: filepath.Base(face)}
	}
}

func (m profileFlowModel) View() string {
	var b strings.Builder
	title := "Backup Profile"
	if m.mode == flowImport {
		title = "Import Backup"
	}
	b.WriteString("  " + StyleTitle.Render(title) + "\n\n")

	switch m.step {
	case stepPath:
		b.WriteString(m.inputBox("Backup file", m.pathInput))
		b.WriteString(m.suggestionsView())
		b.WriteString("\n")
		if m.errMsg != "" {
			b.WriteString(m.textBlock(m.errMsg, StyleError))
			b.WriteString("\n")
		}
		b.WriteString(m.footer("[Tab] Complete • [Enter] Open • [Esc] Back"))

	case stepPick:
		prompt := "Select faces to back up"
		if m.mode == flowImport {
			prompt = "Select faces to import"
		}
		b.WriteString("  " + StyleSubtitle.Render(prompt) + "\n\n")
		b.WriteString(m.listView())
		b.WriteString("\n")
		if len(m.filtered) > 0 {
			b.WriteString("  " + StylePrimary.Render(ansi.Truncate(m.countLine(), maxW(m.width-4, 24), "…")) + "\n")
		}
		if m.errMsg != "" {
			b.WriteString(m.textBlock(m.errMsg, StyleError))
			b.WriteString("\n")
		}
		b.WriteString(m.footer(m.pickHelp()))

	case stepFolder:
		b.WriteString(m.inputBox("Folder", m.folderInput))
		b.WriteString(m.suggestionsView())
		b.WriteString("\n")
		b.WriteString(m.textBlock("The folder is created if it does not exist.", StyleDim))
		b.WriteString("\n")
		if m.errMsg != "" {
			b.WriteString(m.textBlock(m.errMsg, StyleError))
			b.WriteString("\n")
		}
		b.WriteString(m.footer("[Tab] Complete • [Enter] Continue • [Esc] Back"))

	case stepConfirm:
		b.WriteString(m.confirmView())

	case stepWorking:
		b.WriteString(fmt.Sprintf("  %s  %s\n", m.spinner.View(), StyleText.Render(m.status)))

	case stepResult:
		box, titleStyle := StyleSuccessBox, StyleSuccess
		if strings.HasPrefix(m.resultTitle, "✗") {
			box, titleStyle = StyleErrorBox, StyleError
		}
		body := titleStyle.Render(m.resultTitle)
		if len(m.resultDetail) > 0 {
			body += "\n\n" + StyleText.Render(strings.Join(m.resultDetail, "\n"))
		}
		b.WriteString(renderWrappedBox(box, body, m.width, 2))
		b.WriteString("\n")
		b.WriteString(m.footer("[Enter] Back to menu"))
	}
	return b.String()
}

// inputBox frames a text field like the font-list search box.
func (m profileFlowModel) inputBox(label string, input textinput.Model) string {
	w := m.width - 10
	if w < 24 {
		w = 24
	}
	if w > 72 {
		w = 72
	}
	input.Width = maxW(w-len(label)-4, 8)
	box := StyleSearchBox.Width(w).Render(StyleSecondary.Render(label+": ") + input.View())
	var b strings.Builder
	for _, line := range strings.Split(box, "\n") {
		b.WriteString("  " + line + "\n")
	}
	return b.String()
}

// textBlock wraps text to the content width, indents it and applies style.
func (m profileFlowModel) textBlock(text string, style lipgloss.Style) string {
	w := maxW(m.width-4, 24)
	var b strings.Builder
	for _, line := range strings.Split(ansi.Wrap(text, w, " "), "\n") {
		b.WriteString("  " + style.Render(line) + "\n")
	}
	return b.String()
}

func (m profileFlowModel) footer(text string) string {
	return m.textBlock(text, StyleDim)
}

func (m profileFlowModel) listView() string {
	var b strings.Builder
	window := m.windowSize()
	if len(m.filtered) == 0 {
		msg := "No cached fonts to back up. Install a font first."
		if m.mode == flowImport {
			msg = "This backup contains no font files."
		}
		b.WriteString("  " + StyleError.Render(msg) + "\n")
		for i := 1; i < window; i++ {
			b.WriteString("\n")
		}
		return b.String()
	}

	if m.searchOn {
		w := maxW(m.width-10, 24)
		search := m.search
		search.Width = maxW(w-10, 8)
		box := StyleSearchBox.Width(w).Render(StyleSecondary.Render("Search: ") + search.View())
		for _, line := range strings.Split(box, "\n") {
			b.WriteString("  " + line + "\n")
		}
		b.WriteString("\n")
	}

	end := m.offset + window
	if end > len(m.filtered) {
		end = len(m.filtered)
	}
	for i := m.offset; i < end; i++ {
		row := m.rows[m.filtered[i]]
		highlighted := i == m.cursor
		cursor := "  "
		if highlighted {
			cursor = StyleAccent.Render("❯ ")
		}
		b.WriteString("  " + cursor + m.rowContent(row, highlighted) + "\n")
	}
	for i := end - m.offset; i < window; i++ {
		b.WriteString("\n")
	}
	return b.String()
}

func (m profileFlowModel) rowWidth() int {
	return maxW(m.width-4, 24)
}

// rowPlain is the row's full text, used for width checks and the marquee.
func (m profileFlowModel) rowPlain(row faceRow) string {
	marker := "○ "
	if m.selected[row.name] {
		marker = "● "
	}
	s := marker + row.name
	if m.width >= 40 {
		s += "  " + row.archive
	}
	s += "  " + humanSizeTUI(row.size)
	if row.active {
		s += " ★ active"
	}
	return s
}

// rowContent renders one row. The highlighted row scrolls horizontally only
// when its text does not fit; every other row stays truncated.
func (m profileFlowModel) rowContent(row faceRow, highlighted bool) string {
	plain := m.rowPlain(row)
	width := m.rowWidth()
	if highlighted && len([]rune(plain)) > width {
		// The round selection marker stays anchored; only the text after it
		// scrolls, so the selection state is always readable.
		marker, markerStyle := "○ ", StyleDim
		if m.selected[row.name] {
			marker, markerStyle = "● ", StyleSecondary
		}
		rest := string([]rune(plain)[2:]) // marker is two cells
		window, moving := marqueeText(rest, width-2, m.marqueeFrame)
		if moving {
			return markerStyle.Render(marker) + fadeStatus(window, StyleSecondary, len(fadeSteps))
		}
		return markerStyle.Render(marker) + StyleSecondary.Render(window)
	}

	marker := StyleDim.Render("○ ")
	if m.selected[row.name] {
		marker = StyleSecondary.Render("● ")
	}
	nameStyle := StyleText
	if highlighted {
		nameStyle = StyleSecondary
	}
	line := marker + nameStyle.Render(row.name)
	if m.width >= 40 {
		line += "  " + StyleDim.Render(row.archive)
	}
	line += "  " + StyleDim.Render(humanSizeTUI(row.size))
	if row.active {
		line += StyleSuccess.Render(" ★ active")
	}
	return ansi.Truncate(line, width, "…")
}

// ensureMarquee restarts the scroll for the current row and reports whether a
// tick loop must start. It stays idle when nothing is truncated.
func (m *profileFlowModel) ensureMarquee() tea.Cmd {
	m.marqueeFrame = 0
	m.marqueeActive = false
	if m.step == stepPick && len(m.filtered) > 0 {
		plain := m.rowPlain(m.rows[m.filtered[m.cursor]])
		m.marqueeActive = len([]rune(plain)) > m.rowWidth()
	}
	if m.marqueeActive && !m.marqueeRunning {
		m.marqueeRunning = true
		return profileMarqueeTick()
	}
	return nil
}

func (m profileFlowModel) countLine() string {
	end := m.offset + m.windowSize()
	if end > len(m.filtered) {
		end = len(m.filtered)
	}
	line := fmt.Sprintf("Showing %d–%d of %d • %d selected • %s",
		m.offset+1, end, len(m.filtered), len(m.selected), humanSizeTUI(m.selectedSize()))
	return line
}

func (m profileFlowModel) pickHelp() string {
	esc := "Back"
	if strings.TrimSpace(m.search.Value()) != "" {
		esc = "Clear"
	}
	return fmt.Sprintf("[↑↓] Navigate (k/j) • [Space] Toggle • [A] All • [Enter] Continue • [/] Search • [Esc] %s", esc)
}

func (m profileFlowModel) confirmView() string {
	var b strings.Builder
	selected := m.selectedRows()
	action := "Export"
	if m.mode == flowImport {
		action = "Import"
	}
	b.WriteString("  " + StyleText.Render(fmt.Sprintf("%s %d %s (%s)?", action, len(selected), plural(len(selected), "face", "faces"), humanSizeTUI(m.selectedSize()))) + "\n\n")

	var lines []string
	if m.mode == flowBackup {
		// Dedupe while keeping list order: a map would shuffle the names on
		// every render.
		seen := make(map[string]bool)
		var names []string
		for _, row := range selected {
			if !seen[row.archive] {
				seen[row.archive] = true
				names = append(names, row.archive)
			}
		}
		lines = append(lines, "From   : "+strings.Join(names, ", "))
		lines = append(lines, "Folder : "+m.folderInput.Value())
	}
	if m.activeFace != "" {
		active := m.activeFace
		if m.mode == flowImport {
			active += " (will be applied)"
		}
		lines = append(lines, "Active : "+active)
	}
	if len(lines) > 0 {
		b.WriteString(renderWrappedBox(StyleNoteBox, StyleText.Render(strings.Join(lines, "\n")), m.width, 2))
		b.WriteString("\n\n")
	}
	b.WriteString(m.footer(fmt.Sprintf("[Enter] %s • [Esc] Cancel", action)))
	return b.String()
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func humanSizeTUI(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func maxW(a, b int) int {
	if a > b {
		return a
	}
	return b
}
