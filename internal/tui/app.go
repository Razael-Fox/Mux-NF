package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"

	"github.com/Razael-Fox/Mux-NF/internal/config"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/logger"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/Razael-Fox/Mux-NF/internal/updater"
)

type screen int

const (
	screenMenu screen = iota
	screenFetching
	screenInstallSelect
	screenSwitchSelect
	screenRemoveSelect
	screenRemoveConfirm
	screenRemoving
	screenProcessing
	screenClearConfirm
	screenRestoreConfirm
	screenClearing
	screenLogs
	screenUpdateConfirm
	screenUpdating
	screenProfileFlow
)

// profileFlowDoneMsg closes the backup/import flow and returns to the menu.
type profileFlowDoneMsg struct{}

type onlineStatusMsg struct {
	online bool
}

// activeFontMsg carries the result of background active-font detection.
type activeFontMsg struct {
	active map[string]bool
}

// detectActiveCmd runs active-cached-font matching off the UI thread.
func detectActiveCmd(cfg platform.Config, cacheDir string, names []string) tea.Cmd {
	return func() tea.Msg {
		return activeFontMsg{active: installer.ActiveCachedZips(cfg, cacheDir, names)}
	}
}

type onlineTickMsg struct{}

type fontsFetchedMsg struct {
	result github.FetchResult
	err    error
}

type cacheClearedMsg struct {
	err error
}

// cacheEntryRemovedMsg reports the removal of a single cached font archive.
type cacheEntryRemovedMsg struct {
	name string
	err  error
}

// backupDoneMsg reports the result of a background profile backup.
type backupDoneMsg struct {
	count  int
	active string
	err    error
}

type clearBannerMsg struct{}

// AppModel is the root Bubbletea model managing screen routing and global state.
type AppModel struct {
	cfg            platform.Config
	version        string
	screen         screen
	width          int
	height         int
	onlineKnown    bool
	isOnline       bool
	checkingOnline bool
	isOffline      bool

	statusBanner string
	errorBanner  string

	// history is the dynamic screen-navigation stack used for back/cancel
	// handling; see navigation.go.
	history []screen

	menu       menuModel
	spinner    spinner.Model
	fontList   fontListModel
	progress   progressModel
	logViewer  logViewerModel
	confirm    confirmModel
	profile    profileFlowModel
	fetchFonts []github.FontAsset

	// pendingRemove is the cached archive awaiting removal confirmation.
	pendingRemove string
	// pendingRestore holds cached fonts awaiting restore confirmation.
	pendingRestore []github.FontAsset
	// pendingActive is the backed-up active font to re-apply after restore;
	// pendingVerifyHash enables its checksum check.
	pendingActive     *config.ActiveFont
	pendingVerifyHash bool

	// pendingUpdate is the release awaiting confirmation in the update flow.
	pendingUpdate  *updater.Result
	updating       bool // apply in flight; Esc must not cancel a binary replace
	updateStatus   string
	updateHint     string
	updateHintIcon string
}

// detectInitialTermSize resolves terminal dimensions from COLUMNS/COLUMN and HEIGHT/LINES
// environment variables first, falling back to OS terminal ioctl size.
func detectInitialTermSize() (int, int) {
	w := parseEnvInt("COLUMNS", "COLUMN")
	h := parseEnvInt("HEIGHT", "LINES")

	if w <= 0 || h <= 0 {
		if tw, th, err := term.GetSize(os.Stdout.Fd()); err == nil {
			if w <= 0 {
				w = tw
			}
			if h <= 0 {
				h = th
			}
		}
	}

	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	return w, h
}

func parseEnvInt(keys ...string) int {
	for _, k := range keys {
		if raw := strings.TrimSpace(os.Getenv(k)); raw != "" {
			if v, err := strconv.Atoi(raw); err == nil && v > 0 {
				return v
			}
		}
	}
	return 0
}

// NewApp creates a new root Bubbletea model.
func NewApp(cfg platform.Config, version string) AppModel {
	ApplyColorEnv()
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = StyleSecondary

	w, h := detectInitialTermSize()

	menu := newMenuModel()
	menu.width = w
	return AppModel{
		cfg:            cfg,
		version:        version,
		screen:         screenMenu,
		width:          w,
		height:         h,
		menu:           menu,
		spinner:        sp,
		checkingOnline: true,
	}
}

func (m AppModel) Init() tea.Cmd {
	// Check for updates on every startup; the request runs in the background
	// so it never delays the UI.
	return tea.Batch(checkOnlineCmd(), scheduleOnlineTick(), checkUpdateCmd(m.cfg, m.version, false))
}

func scheduleOnlineTick() tea.Cmd {
	return tea.Tick(4*time.Second, func(time.Time) tea.Msg {
		return onlineTickMsg{}
	})
}

func checkOnlineCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return onlineStatusMsg{online: github.CheckOnline(ctx)}
	}
}

func fetchFontsCmd(cacheDir string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := github.FetchFonts(ctx, cacheDir)
		return fontsFetchedMsg{result: res, err: err}
	}
}

func clearCacheCmd(cacheDir, logFile string) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(cacheDir)
		if err != nil && !os.IsNotExist(err) {
			logger.Write(logFile, fmt.Sprintf("Failed to clear cache: %v", err))
			return cacheClearedMsg{err: err}
		}
		for _, entry := range entries {
			if rmErr := os.RemoveAll(filepath.Join(cacheDir, entry.Name())); rmErr != nil {
				logger.Write(logFile, fmt.Sprintf("Failed to clear cache: %v", rmErr))
				return cacheClearedMsg{err: rmErr}
			}
		}
		logger.Write(logFile, "Cache cleared successfully.")
		return cacheClearedMsg{err: nil}
	}
}

// removeCachedFontCmd deletes a single cached archive and any leftover .part
// file from an interrupted download, logging the outcome.
func removeCachedFontCmd(cacheDir, logFile, name string) tea.Cmd {
	return func() tea.Msg {
		if name == "" || name != filepath.Base(name) || name == "." || name == ".." {
			err := fmt.Errorf("invalid cached font name: %q", name)
			logger.Write(logFile, fmt.Sprintf("Failed to remove cached font: %v", err))
			return cacheEntryRemovedMsg{name: name, err: err}
		}
		for _, file := range []string{filepath.Join(cacheDir, name), filepath.Join(cacheDir, name+".part")} {
			if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
				logger.Write(logFile, fmt.Sprintf("Failed to remove cached font %s: %v", name, err))
				return cacheEntryRemovedMsg{name: name, err: err}
			}
		}
		logger.Write(logFile, fmt.Sprintf("Removed cached font %s.", name))
		return cacheEntryRemovedMsg{name: name}
	}
}

// backupProfileCmd saves the cached archive list plus, on Termux, the active
// font identity. Hashing runs off the UI thread; verifyHash is preserved.
func backupProfileCmd(cfg platform.Config, names []string, verify bool) tea.Cmd {
	return func() tea.Msg {
		profile := config.AppConfig{CachedFonts: names, VerifyHash: verify}
		active := ""
		if archive, face, hash, ok := installer.FindActiveFont(cfg, cfg.CacheDir, names); ok {
			profile.ActiveFont = &config.ActiveFont{Archive: archive, Face: face, Hash: hash}
			active = filepath.Base(face)
		}
		if err := config.Save(cfg.ConfigFile, profile); err != nil {
			logger.Write(cfg.LogFile, fmt.Sprintf("Backup failed: %v", err))
			return backupDoneMsg{err: err}
		}
		logger.Write(cfg.LogFile, fmt.Sprintf("Backed up profile with %d cached fonts (active font: %s).", len(names), active))
		return backupDoneMsg{count: len(names), active: active}
	}
}

func scheduleBannerClear() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return clearBannerMsg{}
	})
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		if m.screen == screenMenu {
			m.menu.width = m.width
		}
		if m.screen == screenInstallSelect || m.screen == screenSwitchSelect || m.screen == screenRemoveSelect {
			m.fontList.setSize(m.width, m.height)
		}
		if m.screen == screenProcessing {
			m.progress.setSize(m.width, m.height)
		}
		if m.screen == screenClearConfirm || m.screen == screenRestoreConfirm || m.screen == screenUpdateConfirm ||
			m.screen == screenRemoveConfirm {
			m.confirm.termWidth = m.width
		}
		if m.screen == screenLogs {
			m.logViewer.setSize(m.width, m.height)
		}
		if m.screen == screenProfileFlow {
			m.profile.setSize(m.width, m.height)
			// A resize can start or stop the highlighted row's scroll.
			return m, m.profile.ensureMarquee()
		}
		return m, nil

	case tea.KeyMsg:
		if isEsc(msg) && (m.screen == screenFetching || m.screen == screenClearing || (m.screen == screenUpdating && !m.updating)) {
			m.updating = false
			m.goBack()
			return m, nil
		}
		if msg.String() == "ctrl+c" {
			if m.screen == screenProcessing {
				m.progress.stop()
			} else {
				return m, tea.Quit
			}
		}

	case onlineTickMsg:
		if m.checkingOnline {
			return m, scheduleOnlineTick()
		}
		m.checkingOnline = true
		return m, tea.Batch(checkOnlineCmd(), scheduleOnlineTick())

	case onlineStatusMsg:
		m.checkingOnline = false
		m.onlineKnown = true
		m.isOnline = msg.online
		return m, nil

	case clearBannerMsg:
		m.statusBanner = ""
		m.errorBanner = ""
		return m, nil

	case backupDoneMsg:
		if msg.err != nil {
			m.errorBanner = "Backup failed."
		} else if msg.active != "" {
			m.statusBanner = fmt.Sprintf("Profile backed up (%d cached fonts, active: %s)!", msg.count, msg.active)
		} else {
			m.statusBanner = fmt.Sprintf("Profile backed up (%d cached fonts)!", msg.count)
		}
		return m, scheduleBannerClear()

	case updateCheckMsg:
		if msg.err != nil {
			if msg.manual && m.screen == screenUpdating {
				m.goHome()
				m.errorBanner = "Update check failed: " + msg.err.Error()
				return m, scheduleBannerClear()
			}
			return m, nil
		}
		if !msg.result.UpdateAvailable() {
			if msg.manual && m.screen == screenUpdating {
				m.goHome()
				m.updateHintIcon = "✓"
				m.updateHint = fmt.Sprintf("Already up to date (v%s)", m.version)
				return m, nil
			}
			return m, nil
		}
		if msg.manual && m.screen == screenUpdating {
			m.pendingUpdate = &msg.result
			m.confirm = newConfirmModel(fmt.Sprintf("Update Mux-NF from v%s to %s?", m.version, msg.result.Latest), m.width)
			m.navigateTo(screenUpdateConfirm)
			return m, nil
		}
		m.updateHintIcon = "↑"
		m.updateHint = fmt.Sprintf("%s available · Check for Updates", msg.result.Latest)
		return m, nil

	case updateDoneMsg:
		m.updating = false
		if msg.err != nil {
			m.errorBanner = "Update failed: " + msg.err.Error()
		} else {
			m.updateHintIcon = "✓"
			m.updateHint = fmt.Sprintf("Updated to %s · restart to apply", msg.version)
		}
		m.goHome()
		return m, nil

	case backMsg:
		// Dynamic back handling: return to the screen that opened the current
		// one (e.g. font selection), not always the main menu.
		m.goBack()
		return m, nil

	case profileFlowDoneMsg:
		m.goHome()
		return m, nil

	case finishProcessingMsg:
		// Only honor process completion while actually processing; a late
		// completion signal after cancelling must not hijack navigation.
		if m.screen != screenProcessing {
			return m, nil
		}
		m.goHome()
		return m, nil

	case fontsFetchedMsg:
		if m.screen != screenFetching {
			return m, nil // stale fetch after Esc or a duplicate menu selection
		}
		if msg.err != nil {
			m.errorBanner = msg.err.Error()
			m.goBack()
			return m, scheduleBannerClear()
		}
		m.onlineKnown = true
		m.isOnline = !msg.result.Offline
		m.isOffline = msg.result.Offline
		m.fetchFonts = msg.result.Assets

		title := "Select or Search fonts to Install"
		if m.isOffline {
			title = "[Offline Mode] Select or Search fonts to Install"
		}
		m.fontList = newFontListModel(title, m.fetchFonts, true, m.width, m.height)
		m.navigateTo(screenInstallSelect)
		return m, m.fontList.Init()

	case activeFontMsg:
		if m.screen == screenSwitchSelect || m.screen == screenRemoveSelect {
			m.fontList.active = msg.active
		}
		return m, nil

	case fontsConfirmedMsg:
		if m.screen == screenRemoveSelect {
			if len(msg.fonts) == 0 {
				return m, nil
			}
			chosen := msg.fonts[0].Name
			if m.fontList.active[chosen] {
				m.errorBanner = "Cannot remove the active font. Switch to another font first."
				return m, scheduleBannerClear()
			}
			m.pendingRemove = chosen
			m.confirm = newConfirmModel(fmt.Sprintf("Remove %s from the font cache?", chosen), m.width)
			m.navigateTo(screenRemoveConfirm)
			return m, nil
		}
		if m.screen != screenInstallSelect && m.screen != screenSwitchSelect {
			return m, nil // duplicate Enter already started processing
		}
		if len(msg.fonts) == 0 {
			m.goBack()
			return m, nil
		}
		origin := m.screen
		m.progress = newProgressModel(m.cfg, msg.fonts, m.width, m.height)
		// install-now-or-later applies when installing fonts; Termux font-file search
		// Termux file picker applies on the install flow (and Switch, when a
		// cached archive has several faces). Dynamic per origin screen.
		m.progress.askInstallConfirm = origin == screenInstallSelect
		m.progress.askFileChoice = origin == screenInstallSelect || origin == screenSwitchSelect
		m.navigateTo(screenProcessing)
		return m, m.progress.start()

	case confirmResultMsg:
		if !msg.confirmed {
			m.goBack()
			return m, nil
		}
		// Restore Profile has its own handler (restore profile handler).
		if m.screen == screenRestoreConfirm {
			cmd := m.startRestore()
			return m, cmd
		}
		if m.screen == screenUpdateConfirm {
			res := m.pendingUpdate
			m.pendingUpdate = nil
			if res == nil {
				m.goBack()
				return m, nil
			}
			m.updateStatus = fmt.Sprintf("Updating Mux-NF to %s...", res.Latest)
			m.updating = true
			m.navigateTo(screenUpdating)
			return m, tea.Batch(spinnerTickCmd(m.spinner), applyUpdateCmd(*res))
		}
		if m.screen == screenClearConfirm {
			m.navigateTo(screenClearing)
			return m, tea.Batch(spinnerTickCmd(m.spinner), clearCacheCmd(m.cfg.CacheDir, m.cfg.LogFile))
		}
		if m.screen == screenRemoveConfirm {
			name := m.pendingRemove
			m.pendingRemove = ""
			m.navigateTo(screenRemoving)
			return m, tea.Batch(spinnerTickCmd(m.spinner), removeCachedFontCmd(m.cfg.CacheDir, m.cfg.LogFile, name))
		}
		return m, nil // stale/duplicate result: no confirm screen is showing

	case cacheEntryRemovedMsg:
		if m.screen != screenRemoving {
			return m, nil
		}
		if msg.err != nil {
			m.errorBanner = fmt.Sprintf("Failed to remove %s: %v", msg.name, msg.err)
		} else {
			m.statusBanner = fmt.Sprintf("Removed %s from cache.", msg.name)
		}
		m.goHome()
		return m, scheduleBannerClear()

	case cacheClearedMsg:
		if m.screen != screenClearing {
			return m, nil
		}
		if msg.err != nil {
			m.errorBanner = fmt.Sprintf("Failed to clear cache: %v", msg.err)
		} else {
			m.statusBanner = "Cache cleared successfully!"
		}
		m.goHome()
		return m, scheduleBannerClear()

	case menuSelectedMsg:
		if m.screen != screenMenu {
			return m, nil
		}
		m.statusBanner = ""
		m.errorBanner = ""
		switch msg.action {
		case ActionInstall:
			m.navigateTo(screenFetching)
			return m, tea.Batch(spinnerTickCmd(m.spinner), fetchFontsCmd(m.cfg.CacheDir))

		case ActionSwitch:
			cached, err := github.ListCached(m.cfg.CacheDir)
			if err != nil {
				m.errorBanner = err.Error()
				return m, scheduleBannerClear()
			}
			if len(cached) == 0 {
				m.errorBanner = "No fonts found in cache. Please install new fonts first."
				return m, scheduleBannerClear()
			}
			m.fontList = newFontListModel("Select a Cached Font to Activate", cached, false, m.width, m.height)
			m.navigateTo(screenSwitchSelect)

			// Termux: mark the cached archive matching the active font file.
			// Runs in the background so entering the screen never blocks on hashing.
			cmds := []tea.Cmd{m.fontList.Init()}
			if m.cfg.Platform == platform.Termux {
				names := make([]string, 0, len(cached))
				for _, f := range cached {
					names = append(names, f.Name)
				}
				cmds = append(cmds, detectActiveCmd(m.cfg, m.cfg.CacheDir, names))
			}
			return m, tea.Batch(cmds...)

		case ActionRemove:
			cached, err := github.ListCached(m.cfg.CacheDir)
			if err != nil {
				m.errorBanner = err.Error()
				return m, scheduleBannerClear()
			}
			if len(cached) == 0 {
				m.errorBanner = "No fonts found in cache to remove."
				return m, scheduleBannerClear()
			}
			m.fontList = newFontListModel("Select a Cached Font to Remove", cached, false, m.width, m.height)
			m.navigateTo(screenRemoveSelect)

			// Termux: mark the active archive so it cannot be removed by mistake.
			cmds := []tea.Cmd{m.fontList.Init()}
			if m.cfg.Platform == platform.Termux {
				names := make([]string, 0, len(cached))
				for _, f := range cached {
					names = append(names, f.Name)
				}
				cmds = append(cmds, detectActiveCmd(m.cfg, m.cfg.CacheDir, names))
			}
			return m, tea.Batch(cmds...)

		case ActionLogs:
			m.logViewer = newLogViewerModel(m.cfg.LogFile, m.width, m.height)
			m.navigateTo(screenLogs)
			return m, nil

		case ActionBackup:
			m.profile = newProfileFlow(flowBackup, m.cfg, m.version, m.width, m.height)
			m.profile.loadFaces()
			m.navigateTo(screenProfileFlow)
			// Resolve the applied face in the background when the profile does
			// not already record it.
			if m.profile.activeFace == "" && len(m.profile.rows) > 0 {
				archives := make([]string, 0, len(m.profile.rows))
				seen := make(map[string]bool)
				for _, row := range m.profile.rows {
					if !seen[row.archive] {
						archives = append(archives, row.archive)
						seen[row.archive] = true
					}
				}
				return m, detectActiveFaceCmd(m.cfg, archives)
			}
			return m, nil

		case ActionImport:
			m.profile = newProfileFlow(flowImport, m.cfg, m.version, m.width, m.height)
			m.navigateTo(screenProfileFlow)
			return m, nil

		case ActionRestore:
			conf, err := config.Load(m.cfg.ConfigFile)
			if err != nil || conf == nil || len(conf.CachedFonts) == 0 {
				m.errorBanner = "No backup profile found or profile is empty."
				return m, scheduleBannerClear()
			}
			toRestore := make([]github.FontAsset, 0, len(conf.CachedFonts))
			for _, name := range conf.CachedFonts {
				toRestore = append(toRestore, github.FontAsset{
					Name:        name,
					DownloadURL: github.DirectDownloadBase + name,
				})
			}
			// The active font only exists on Termux (single-file setup).
			m.pendingActive = nil
			m.pendingVerifyHash = conf.VerifyHash
			if conf.ActiveFont != nil && m.cfg.Platform == platform.Termux {
				m.pendingActive = conf.ActiveFont
			}
			// Restore Profile Menu: confirm before restoring (restore profile handler).
			m.pendingRestore = toRestore
			message := fmt.Sprintf("Restore %d cached font(s) from profile?", len(toRestore))
			if m.pendingActive != nil {
				message += fmt.Sprintf("\nActive font: %s (will be re-applied)", filepath.Base(m.pendingActive.Face))
			}
			m.confirm = newConfirmModel(message, m.width)
			m.navigateTo(screenRestoreConfirm)
			return m, nil

		case ActionClear:
			m.confirm = newConfirmModel("Are you sure you want to clear the font cache?", m.width)
			m.navigateTo(screenClearConfirm)
			return m, nil

		case ActionUpdate:
			m.updateHint = ""
			m.updateHintIcon = ""
			m.updateStatus = "Checking for updates..."
			m.navigateTo(screenUpdating)
			return m, tea.Batch(spinnerTickCmd(m.spinner), checkUpdateCmd(m.cfg, m.version, true))

		case ActionExit:
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	switch m.screen {
	case screenMenu:
		m.menu, cmd = m.menu.Update(msg)
	case screenFetching, screenClearing, screenRemoving:
		m.spinner, cmd = m.spinner.Update(msg)
	case screenUpdating:
		m.spinner, cmd = m.spinner.Update(msg)
	case screenInstallSelect, screenSwitchSelect, screenRemoveSelect:
		m.fontList, cmd = m.fontList.Update(msg)
	case screenProcessing:
		m.progress, cmd = m.progress.Update(msg)
	case screenClearConfirm, screenRestoreConfirm, screenUpdateConfirm, screenRemoveConfirm:
		m.confirm, cmd = m.confirm.Update(msg)
	case screenLogs:
		m.logViewer, cmd = m.logViewer.Update(msg)
	case screenProfileFlow:
		m.profile, cmd = m.profile.Update(msg)
	}
	return m, cmd
}

func (m AppModel) View() string {
	var b strings.Builder

	b.WriteString(RenderHeader(m.version, m.cfg.OSIcon, m.cfg.DisplayUser, m.cfg.Platform.DisplayName(), m.onlineKnown, m.isOnline, m.width))
	b.WriteString("\n\n")

	if m.errorBanner != "" {
		b.WriteString(renderWrappedBox(StyleErrorBox, StyleError.Render("Error: "+m.errorBanner), m.width, 2))
		b.WriteString("\n\n")
	} else if m.statusBanner != "" {
		b.WriteString(renderWrappedBox(StyleNoteBox, StyleSuccess.Render("✓ "+m.statusBanner), m.width, 2))
		b.WriteString("\n\n")
	}

	switch m.screen {
	case screenMenu:
		b.WriteString(m.menu.View())
	case screenFetching:
		b.WriteString(fmt.Sprintf("  %s  %s", m.spinner.View(), StyleText.Render("Fetching font list from GitHub...")))
	case screenClearing:
		b.WriteString(fmt.Sprintf("  %s  %s", m.spinner.View(), StyleText.Render("Clearing cache directory...")))
	case screenInstallSelect, screenSwitchSelect, screenRemoveSelect:
		b.WriteString(m.fontList.View())
	case screenProcessing:
		b.WriteString(m.progress.View())
	case screenRemoving:
		b.WriteString(fmt.Sprintf("  %s  %s", m.spinner.View(), StyleText.Render("Removing cached font...")))
	case screenClearConfirm, screenRestoreConfirm, screenRemoveConfirm:
		b.WriteString(m.confirm.View())
	case screenUpdateConfirm:
		b.WriteString(m.confirm.View())
	case screenUpdating:
		b.WriteString(m.updateView())
	case screenLogs:
		b.WriteString(m.logViewer.View())
	case screenProfileFlow:
		b.WriteString(m.profile.View())
	}

	// Footer notices stay out of the main content and only run on the menu,
	// where there is room for them.
	if m.screen == screenMenu {
		b.WriteString(m.updateFooterView())
	}

	content := b.String()
	if m.width > 0 && m.height > 0 {
		return lipgloss.NewStyle().
			Width(m.width).
			Height(m.height).
			MaxWidth(m.width).
			MaxHeight(m.height).
			Render(content)
	}
	return content
}

// startRestore launches the dedicated restore-profile handler. Cached fonts
// are not re-downloaded, no Termux font-file question is asked, each font is
// installed at most once, and late completion signals cannot hijack navigation.
func (m *AppModel) startRestore() tea.Cmd {
	logger.Write(m.cfg.LogFile, fmt.Sprintf("Started restore of %d fonts from profile.", len(m.pendingRestore)))
	m.progress = newProgressModel(m.cfg, m.pendingRestore, m.width, m.height)
	m.progress.askInstallConfirm = false
	m.progress.askFileChoice = false
	m.progress.holdResult = true
	if m.pendingActive != nil {
		m.progress.active = &activeFontJob{
			archive: m.pendingActive.Archive,
			face:    m.pendingActive.Face,
			hash:    m.pendingActive.Hash,
			verify:  m.pendingVerifyHash,
		}
	}
	m.navigateTo(screenProcessing)
	return m.progress.start()
}
