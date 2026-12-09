package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"

	"github.com/Razael-Fox/Mux-NF/internal/downloader"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/logger"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/Razael-Fox/Mux-NF/internal/tui"
	"github.com/Razael-Fox/Mux-NF/internal/updater"
)

// Version is the application version (can be overridden via -ldflags "-X main.Version=...").
var Version = "2.3.2"

type cliArgs struct {
	fonts       []string
	clearCache  bool
	showHelp    bool
	showVer     bool
	listFonts   bool
	update      bool
	checkUpdate bool
}

func parseArgs(args []string) (cliArgs, error) {
	var parsed cliArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			parsed.showHelp = true
		case arg == "-v" || arg == "--version":
			parsed.showVer = true
		case arg == "-c" || arg == "--cache" || arg == "--clear":
			parsed.clearCache = true
		case arg == "-u" || arg == "--update":
			parsed.update = true
		case arg == "--check-update":
			parsed.checkUpdate = true
		case arg == "-f" || arg == "--font" || arg == "-i" || arg == "--install":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				parsed.listFonts = true
			} else {
				i++
				addFontList(&parsed.fonts, args[i])
			}
		case strings.HasPrefix(arg, "--font="):
			if v := strings.TrimPrefix(arg, "--font="); v == "" {
				parsed.listFonts = true
			} else {
				addFontList(&parsed.fonts, v)
			}
		case strings.HasPrefix(arg, "--install="):
			if v := strings.TrimPrefix(arg, "--install="); v == "" {
				parsed.listFonts = true
			} else {
				addFontList(&parsed.fonts, v)
			}
		case strings.HasPrefix(arg, "-"):
			return parsed, fmt.Errorf("unknown option: %s (use --help for usage)", arg)
		default:
			addFontList(&parsed.fonts, arg)
		}
	}
	return parsed, nil
}

func addFontList(dst *[]string, raw string) {
	for _, part := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			*dst = append(*dst, trimmed)
		}
	}
}

func printHelp() {
	fmt.Print(helpText(Version, terminalWidth()))
}

const (
	helpIndent        = 2
	helpFlagGap       = 2
	helpMinDescWidth  = 24
	helpFallbackWidth = 80
)

type helpOption struct {
	flags string
	desc  string
}

// helpText renders help sized to width; every line fits, narrow screens fall back to a single column.
func helpText(version string, width int) string {
	if width < 1 {
		width = 1
	}
	indent := min(helpIndent, width-1)
	var b strings.Builder

	appendWrapped(&b, fmt.Sprintf("Mux-NF v%s — Interactive Nerd Font Manager for Termux, macOS, and Linux", version), width, 0, tui.StyleTitle)
	b.WriteString("\n")

	appendWrapped(&b, "Usage:", width, 0, tui.StylePrimary)
	appendWrapped(&b, "mux-nf [options] [fonts...]", width, indent, tui.StyleText)
	b.WriteString("\n")

	appendWrapped(&b, "Options:", width, 0, tui.StylePrimary)

	options := []helpOption{
		{"-i, --install <list>", "Specify one or more fonts to install (comma-separated); with no font name, print available fonts and exit.\nExample: mux-nf --install FiraCode"},
		{"-f, --font <list>", "Alias for --install (comma-separated); with no font name, print available fonts and exit.\nExample: mux-nf --font \"JetBrainsMono,RobotoMono\""},
		{"-c, --cache, --clear", "Clear the font cache before proceeding."},
		{"-u, --update", "Check GitHub Releases and update mux-nf to the latest version."},
		{"--check-update", "Print whether a newer version is available and exit."},
		{"-v, --version", "Print version and exit."},
		{"-h, --help", "Display this help message."},
	}

	flagW := 0
	for _, o := range options {
		flagW = max(flagW, ansi.StringWidth(o.flags))
	}
	wide := width >= indent+flagW+helpFlagGap+helpMinDescWidth

	for _, o := range options {
		if wide {
			first := strings.Repeat(" ", indent) + tui.StyleSecondary.Render(o.flags) +
				strings.Repeat(" ", flagW-ansi.StringWidth(o.flags)+helpFlagGap)
			cont := strings.Repeat(" ", indent+flagW+helpFlagGap)
			for i, line := range wrapText(o.desc, width-indent-flagW-helpFlagGap) {
				prefix := cont
				if i == 0 {
					prefix = first
				}
				b.WriteString(prefix + tui.StyleText.Render(line) + "\n")
			}
			continue
		}
		for _, line := range wrapText(o.flags, max(width-indent, 1)) {
			b.WriteString(strings.Repeat(" ", indent) + tui.StyleSecondary.Render(line) + "\n")
		}
		descIndent := min(indent+2, width-1)
		for _, line := range wrapText(o.desc, max(width-descIndent, 1)) {
			b.WriteString(strings.Repeat(" ", descIndent) + tui.StyleText.Render(line) + "\n")
		}
	}
	b.WriteString("\n")

	appendWrapped(&b, "Interactive Mode:", width, 0, tui.StylePrimary)
	appendWrapped(&b, "Run mux-nf without font arguments to launch the TUI menu.", width, indent, tui.StyleText)
	b.WriteString("\n")

	appendWrapped(&b, "Authentication (optional):", width, 0, tui.StylePrimary)
	appendWrapped(&b, "To avoid GitHub API rate limits, export GITHUB_TOKEN (or GH_TOKEN), or log in with the GitHub CLI (gh auth login). The token is detected automatically.", width, indent, tui.StyleText)

	return b.String()
}

func appendWrapped(b *strings.Builder, text string, width, indent int, style lipgloss.Style) {
	pad := strings.Repeat(" ", indent)
	for _, line := range wrapText(text, max(width-indent, 1)) {
		b.WriteString(pad + style.Render(line) + "\n")
	}
}

func wrapText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	var lines []string
	for _, para := range strings.Split(text, "\n") {
		lines = append(lines, wrapPara(para, width)...)
	}
	return lines
}

// wrapPara word-wraps para to width cells, hard-breaking over-long words.
func wrapPara(para string, width int) []string {
	if para == "" {
		return []string{""}
	}
	var lines []string
	var line []rune
	for _, field := range strings.Fields(para) {
		word := []rune(field)
		for len(word) > width {
			if len(line) > 0 {
				lines = append(lines, string(line))
				line = nil
			}
			lines = append(lines, string(word[:width]))
			word = word[width:]
		}
		need := len(word)
		if len(line) > 0 {
			need++ // space
		}
		if len(line)+need > width {
			lines = append(lines, string(line))
			line = nil
		}
		if len(line) > 0 {
			line = append(line, ' ')
		}
		line = append(line, word...)
	}
	if len(line) > 0 {
		lines = append(lines, string(line))
	}
	return lines
}

func terminalWidth() int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("COLUMNS"))); err == nil && n > 0 {
		return n
	}
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		return w
	}
	return helpFallbackWidth
}

// printFontList prints available font names once (no TUI) and returns exit code.
func printFontList(cfg platform.Config) int {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	res, err := github.FetchFonts(ctx, cfg.CacheDir)
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching font list: %v\n", err)
		return 1
	}
	if res.Offline {
		fmt.Println("[Offline Mode] Using cached fonts only.")
	}
	names := make([]string, 0, len(res.Assets))
	for _, a := range res.Assets {
		names = append(names, a.Name)
	}
	fmt.Print(renderFontList(names))
	return 0
}

func renderFontList(names []string) string {
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	var b strings.Builder
	fmt.Fprintf(&b, "Available fonts (%d):\n", len(names))
	for _, name := range names {
		b.WriteString("  " + name + "\n")
	}
	b.WriteString("\nUse: mux-nf --install <name>\n")
	return b.String()
}

func clearCache(cfg platform.Config) error {
	entries, err := os.ReadDir(cfg.CacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if rmErr := os.RemoveAll(filepath.Join(cfg.CacheDir, entry.Name())); rmErr != nil {
			return rmErr
		}
	}
	logger.Write(cfg.LogFile, "Cache cleared successfully.")
	return nil
}

func runHeadlessInstall(cfg platform.Config, requested []string) int {
	fmt.Println("Fetching available fonts from GitHub...")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	res, err := github.FetchFonts(ctx, cfg.CacheDir)
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching font list: %v\n", err)
		return 1
	}
	if res.Offline {
		fmt.Println("[Offline Mode] Using cached fonts only.")
	}

	matches := matchFonts(res.Assets, requested)
	if len(matches) == 0 {
		fmt.Fprintln(os.Stderr, "No matching fonts found to install.")
		return 1
	}

	fmt.Printf("Starting installation of %d font(s)...\n", len(matches))
	hasFailure := false
	for i, font := range matches {
		fmt.Printf("[%d/%d] Processing: %s\n", i+1, len(matches), font.Name)
		zipPath := filepath.Join(cfg.CacheDir, font.Name)

		if _, err := os.Stat(zipPath); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", font.Name)
			lastPct := -1
			err := downloader.Download(context.Background(), font.DownloadURL, zipPath, func(_, _ int64, ratio float64) {
				pct := int(math.Round(ratio * 100))
				if pct != lastPct {
					fmt.Printf("\rProgress: %d%%", pct)
					lastPct = pct
				}
			})
			fmt.Println()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to download %s: %v\n", font.Name, err)
				logger.Write(cfg.LogFile, fmt.Sprintf("Failed to download %s: %v", font.Name, err))
				hasFailure = true
				continue
			}
			logger.Write(cfg.LogFile, fmt.Sprintf("Downloaded %s successfully.", font.Name))
		} else {
			fmt.Println("Using cached zip file.")
		}

		fmt.Println("Installing...")
		if err := installer.Install(zipPath, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to install %s: %v\n", font.Name, err)
			logger.Write(cfg.LogFile, fmt.Sprintf("Failed to install %s: %v", font.Name, err))
			hasFailure = true
			continue
		}
		logger.Write(cfg.LogFile, fmt.Sprintf("Installed %s successfully.", font.Name))
		fmt.Printf("Successfully installed %s\n", font.Name)
	}

	if hasFailure {
		return 1
	}
	fmt.Println("All done!")
	return 0
}

func matchFonts(available []github.FontAsset, requested []string) []github.FontAsset {
	var matches []github.FontAsset
	seen := make(map[string]bool)

	for _, req := range requested {
		lower := strings.ToLower(req)
		var found *github.FontAsset

		// Exact match first, then .zip suffix match, then prefix match.
		for i := range available {
			fn := strings.ToLower(available[i].Name)
			if fn == lower || fn == lower+".zip" {
				found = &available[i]
				break
			}
		}
		if found == nil {
			for i := range available {
				fn := strings.ToLower(available[i].Name)
				if strings.HasPrefix(fn, lower) {
					found = &available[i]
					break
				}
			}
		}

		if found != nil {
			if !seen[found.Name] {
				matches = append(matches, *found)
				seen[found.Name] = true
			}
		} else {
			fmt.Fprintf(os.Stderr, "Warning: Font not found matching %q\n", req)
		}
	}
	return matches
}

// runUpdate checks for a newer release and, when apply is set, installs it in
// place of the running binary. It returns the process exit code.
func runUpdate(cfg platform.Config, apply bool) int {
	timeout := 20 * time.Second
	if apply {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fmt.Printf("Current version: v%s\n", Version)
	res, err := updater.Check(ctx, cfg, Version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update check failed: %v\n", err)
		return 1
	}
	if !res.UpdateAvailable() {
		fmt.Printf("mux-nf is up to date (%s).\n", res.Latest)
		return 0
	}

	fmt.Printf("Update available: %s -> %s\n", "v"+Version, res.Latest)
	if !apply {
		return 0
	}

	exe, err := updater.SelfPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		return 1
	}

	fmt.Printf("Downloading %s...\n", res.Asset.Name)
	lastPct := -1
	err = updater.Apply(ctx, res.Asset, exe, func(_, total int64, ratio float64) {
		if total <= 0 {
			return
		}
		pct := int(math.Round(ratio * 100))
		if pct != lastPct {
			fmt.Printf("\rProgress: %d%%", pct)
			lastPct = pct
		}
	})
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		return 1
	}
	fmt.Printf("Updated to %s. Restart mux-nf to use the new version.\n", res.Latest)
	return 0
}

func main() {
	cfg := platform.Detect()
	if err := platform.EnsureDirs(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize directories: %v\n", err)
		os.Exit(1)
	}

	parsed, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	if parsed.showHelp {
		printHelp()
		return
	}

	if parsed.showVer {
		fmt.Printf("mux-nf v%s (%s/%s)\n", Version, cfg.Platform, cfg.Arch)
		return
	}

	if parsed.update || parsed.checkUpdate {
		os.Exit(runUpdate(cfg, parsed.update))
	}

	if parsed.listFonts && len(parsed.fonts) == 0 {
		os.Exit(printFontList(cfg))
	}

	if parsed.clearCache {
		fmt.Println("Clearing cache...")
		if err := clearCache(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to clear cache: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Cache cleared.")
		if len(parsed.fonts) == 0 {
			return
		}
	}

	if len(parsed.fonts) > 0 {
		os.Exit(runHeadlessInstall(cfg, parsed.fonts))
	}

	// Interactive TUI mode inside alternate screen buffer.
	app := tui.NewApp(cfg, Version)
	p := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal error: %v\n", err)
		os.Exit(1)
	}
}
