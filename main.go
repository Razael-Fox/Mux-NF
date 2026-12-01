package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Razael-Fox/Mux-NF/internal/downloader"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/installer"
	"github.com/Razael-Fox/Mux-NF/internal/logger"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/Razael-Fox/Mux-NF/internal/tui"
)

// Version is the application version (can be overridden via -ldflags "-X main.Version=...").
var Version = "2.0.0"

type cliArgs struct {
	fonts      []string
	clearCache bool
	showHelp   bool
	showVer    bool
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
		case arg == "-f" || arg == "--font" || arg == "-i" || arg == "--install":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return parsed, fmt.Errorf("option %s requires a font name or comma-separated list", arg)
			}
			i++
			addFontList(&parsed.fonts, args[i])
		case strings.HasPrefix(arg, "--font="):
			addFontList(&parsed.fonts, strings.TrimPrefix(arg, "--font="))
		case strings.HasPrefix(arg, "--install="):
			addFontList(&parsed.fonts, strings.TrimPrefix(arg, "--install="))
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
	fmt.Printf(`Mux-NF v%s — Interactive Nerd Font Manager for Termux, macOS, and Linux

Usage:
  mux-nf [options] [fonts...]

Options:
  -i, --install <list>  Specify one or more fonts to install (comma-separated).
                        Example: mux-nf --install FiraCode
  -f, --font <list>     Alias for --install (comma-separated).
                        Example: mux-nf --font "JetBrainsMono,RobotoMono"
  -c, --cache, --clear  Clear the font cache before proceeding.
  -v, --version         Print version and exit.
  -h, --help            Display this help message.

Interactive Mode:
  Run mux-nf without font arguments to launch the TUI menu.

Authentication (optional):
  To avoid GitHub API rate limits, export GITHUB_TOKEN (or GH_TOKEN), or log in
  with the GitHub CLI (gh auth login). The token is detected automatically.
`, Version)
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
