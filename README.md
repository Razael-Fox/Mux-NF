# Mux-NF

<div align="center">
  <br/>
  <p><strong>A Blazing-Fast Interactive CLI Nerd Font Manager for Termux, macOS, and Linux — written in Go.</strong></p>
</div>

## Overview
Mux-NF v2.0.0 is a memory-safe, single-binary Nerd Font manager built with **Go** and the **Charmbracelet** TUI ecosystem (`bubbletea`, `bubbles`, and `lipgloss`). Wrapped in a Tokyo Night aesthetic, it delivers instant startup (`<10ms`), low memory footprint (`~10MB`), and smooth interactive terminal workflows without any runtime dependencies.

## Features
- **Single Static/Native Binary:** Zero runtime dependencies — no Node.js or `node_modules` required.
- **Memory-Safe Streaming:** Streams zip downloads directly to disk (with atomic `.part` files) and extracts `.ttf`/`.otf` entries via Go's `archive/zip` without loading entire archives into memory.
- **Interactive TUI (Alternate Screen):**
  - Global header showing version, platform (`Termux` / `macOS` / `Linux`), and live online/offline status.
  - Real-time searchable multi-select font list with cached indicators (`✓`) and virtual scrolling.
  - Live download & installation progress bar + queue status.
  - Scrollable, colorized activity log viewer.
  - Profile backup & restore (`config.json`).
- **Offline Fallback:** If GitHub is unreachable or the API rate limit is hit, Mux-NF falls back to the release page HTML and then to locally cached `.zip` archives.
- **Headless CLI Mode:** Scriptable non-interactive flags for automation.

## Installation

Run this single command in your terminal:

```bash
curl -fsSL https://mux-nf.razael-fox.my.id/install | bash
```

> **Fallback:** Install directly from GitHub:
> ```bash
> curl -fsSL https://raw.githubusercontent.com/Razael-Fox/Mux-NF/main/install.sh | bash
> ```

### Build from Source

```bash
git clone https://github.com/Razael-Fox/Mux-NF.git
cd Mux-NF
CGO_ENABLED=1 go build -ldflags="-s -w" -o mux-nf .
```

### Cross-Compilation

```bash
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o build/mux-nf-linux-arm64 .
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o build/mux-nf-linux-amd64 .
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o build/mux-nf-darwin-arm64 .
```

## Usage

### Authentication (optional but recommended)

GitHub limits unauthenticated API requests to 60 per hour per IP — shared or
mobile networks can hit this quickly. Mux-NF handles that automatically (it
falls back to the release page, then to cached fonts), but you can avoid it
entirely by providing a token:

- **GitHub CLI (automatic):** if `gh` is installed and logged in, Mux-NF uses
  `gh auth token` on its own.
  ```bash
  gh auth login
  ```
- **Environment variable:**
  ```bash
  export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
  ```
  `GH_TOKEN` is also recognized.

- **Interactive Mode:** Launch the full-screen TUI menu:
  ```bash
  mux-nf
  ```
- **Headless Install:** Install specific fonts directly:
  ```bash
  mux-nf --install FiraCode
  mux-nf --font "FiraCode,JetBrainsMono"
  mux-nf FiraCode Meslo JetBrainsMono
  ```
- **Clear Cache:** Free up storage space:
  ```bash
  mux-nf --cache
  ```
- **Help & Version:**
  ```bash
  mux-nf --help
  mux-nf --version
  ```

## Tech Stack
- [Go](https://go.dev/) (`net/http`, `archive/zip`)
- [Bubbletea](https://github.com/charmbracelet/bubbletea) (TUI Framework)
- [Bubbles](https://github.com/charmbracelet/bubbles) (`textinput`, `spinner`, `viewport`)
- [Lipgloss](https://github.com/charmbracelet/lipgloss) (Tokyo Night styling)

## Credits
Built by [Razael](https://github.com/Razael-Fox).
