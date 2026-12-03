## 🔄 Proposal: Rewrite Mux-NF from TypeScript/Node.js to Go

**Type:** `enhancement` `refactor` `performance`

---

## 📋 Background

Mux-NF is currently written in **TypeScript + React Ink** and runs on the Node.js runtime. After deep analysis of the codebase, several structural performance bottlenecks were found — meaning they can't be solved with a small patch but are rooted in the runtime choice itself.

This proposal suggests a full rewrite to **Go**, using the **Charmbracelet** TUI ecosystem (**Bubbletea + Bubbles + Lipgloss**).

---

## 🐛 Current Problems

- **Slow startup** (~300–400ms) just from booting the Node.js runtime
- **High RAM usage** (~60MB+ idle) because of the V8 engine and React reconciler
- **`node_modules`** hundreds of MB in size — a real problem on Termux
- **Blocking I/O** in several critical functions (`findFilesRecursively`, logger, configurator)
- **3-second cooling-period workaround** between installs instead of proper memory management
- **Double DNS check** before fetching adds 100–500ms latency on slow networks
- **No single binary** — users must install Node.js + npm first

---

## ✅ Target After Rewrite

| Metric | Now (Node.js) | Target (Go) |
|---|---|---|
| Startup time | ~350ms | <10ms |
| RAM idle | ~65MB | ~10MB |
| Distribution size | ~150MB (with node_modules) | ~6MB (single binary) |
| Runtime dependency | Node.js v18+ | None |
| Install on Termux | `npm install -g` | Single file binary |

---

## 🛠️ Go Tech Stack

| Need | Library |
|---|---|
| TUI Framework | [`bubbletea`](https://github.com/charmbracelet/bubbletea) |
| Ready-made UI components | [`bubbles`](https://github.com/charmbracelet/bubbles) |
| Styling & color | [`lipgloss`](https://github.com/charmbracelet/lipgloss) |
| HTTP Client | `net/http` (stdlib) |
| ZIP Extraction | `archive/zip` (stdlib) |
| Cross-compile | `GOOS=linux GOARCH=arm64 go build` |

---

## 🎨 TUI Design

### Screen Structure

All screens run in an **alternate screen buffer** (`\x1b[?1049h`) — same as the current implementation, so the user's terminal isn't polluted with output.

---

### Screen 1 — Header (Global, always shown)

```
╭──────────────────────────────────────────────────╮
│   Mux-NF  v2.0.0          Termux │ online   │
╰──────────────────────────────────────────────────╯
```

- Nerd Font icon in the title (same as now)
- Platform badge and internet status badge on the right
- Color: Tokyo Night theme (`#7aa2f7` primary, `#bb9af7` secondary)

---

### Screen 2 — Main Menu

```
  Main Menu

  ❯  Install New Fonts
     Switch Active Font
     View Logs
     Backup Profile
     Restore Profile
     Clear Cache
     Exit

   ↑↓ Navigate  •  Enter Select
```

- Navigate with arrow keys
- Accent-colored cursor `❯`
- Selected item highlighted

---

### Screen 3 — Font List (Searchable)

```
  Select Fonts to Install

  ╭ Search ──────────────────╮
  │ Fira                     │
  ╰──────────────────────────╯

  ❯ ○  FiraCode.zip           (cached) ✓
     ○  FiraMono.zip
     ○  FiraCode Nerd Font.zip

  Showing 1–3 of 3 results
  Space: Toggle  •  Enter: Confirm  •  Esc: Back
```

- Real-time filter as you type
- Multi-select toggle `○` / `●`
- Cached items marked green + ` ✓`
- Virtual scrolling for long lists

---

### Screen 4 — Processing / Download

```
  Installing Fonts  (2 / 5)

  Font      :  FiraCode.zip
  Status    :  Downloading...

  ████████████████░░░░░░░░░░░░░░  54%

  ✓  NerdFontsSymbolsOnly.zip
  ✓  Hack.zip
  …  FiraCode.zip              ← processing
  -  JetBrainsMono.zip
  -  Meslo.zip
```

- Unicode block progress bar (`█` / `░`)
- Font queue list with per-item status
- Status: `✓` done, `✗` failed, `…` processing, `-` waiting

---

### Screen 5 — Spinner (Loading)

```
  ⠸  Fetching font list from GitHub...
```

- Braille spinner animation `⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏`
- Provided via `bubbles/spinner`

---

### Screen 6 — Log Viewer

```
  Logs                                        [Q] Close

  2026-11-30 23:00:01  Downloaded FiraCode.zip successfully.
  2026-11-30 23:00:04  Installed FiraCode.zip successfully.
  2026-11-30 23:01:12  Failed to download Hack.zip: timeout

   ↑↓ Scroll
```

- Scrollable log viewer via `bubbles/viewport`
- Timestamp per line
- Red for errors, green for success

---

## 📁 Go Directory Structure (Plan)

```
Mux-NF/
├── main.go
├── go.mod
├── go.sum
├── internal/
│   ├── tui/
│   │   ├── app.go          # Root Bubbletea model
│   │   ├── menu.go         # Main menu screen
│   │   ├── fontlist.go     # Searchable + multi-select list
│   │   ├── progress.go     # Download progress screen
│   │   ├── logviewer.go    # Log viewer screen
│   │   └── styles.go       # Lipgloss Tokyo Night theme
│   ├── github/
│   │   └── client.go       # Fetch font list from GitHub API
│   ├── downloader/
│   │   └── download.go     # Stream download + progress
│   ├── installer/
│   │   └── install.go      # ZIP extract + font copy
│   └── platform/
│       └── detect.go       # Termux / macOS / Linux detection
├── AGENTS.md
├── GEMINI.md
└── README.md
```

---

## 🗺️ Work Plan

- [ ] Set up Go project (`go mod init`, directory structure)
- [ ] Port `platform/detect.go` — Termux/macOS/Linux detection
- [ ] Port `github/client.go` — fetch font list, offline fallback
- [ ] Port `downloader/download.go` — streaming download with progress callback
- [ ] Port `installer/install.go` — extract ZIP + copy font file
- [ ] Implement TUI: `styles.go` (Tokyo Night theme via Lipgloss)
- [ ] Implement TUI: `menu.go` (main menu with navigation)
- [ ] Implement TUI: `fontlist.go` (searchable + multi-select)
- [ ] Implement TUI: `progress.go` (download/install progress screen)
- [ ] Implement TUI: `logviewer.go` (scrollable log viewer)
- [ ] Implement TUI: `app.go` (root model, screen routing)
- [ ] CLI args (non-interactive mode: `mux-nf --install FiraCode`)
- [ ] Cross-compile for `linux/arm64` (Termux), `linux/amd64`, `darwin/arm64`
- [ ] Update `install.sh` for binary distribution
- [ ] Update `README.md`

---

## 🔗 References

- [Bubbletea — GitHub](https://github.com/charmbracelet/bubbletea)
- [Bubbles — GitHub](https://github.com/charmbracelet/bubbles)
- [Lipgloss — GitHub](https://github.com/charmbracelet/lipgloss)
- [Tokyo Night Theme Colors](https://github.com/folke/tokyonight.nvim)
- [Nerd Fonts GitHub Releases API](https://api.github.com/repos/ryanoasis/nerd-fonts/releases/latest)
