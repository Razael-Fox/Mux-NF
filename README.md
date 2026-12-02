# Mux-NF

<div align="center">
  <br/>
  <p><strong>A Blazing-Fast Interactive CLI Nerd Font Manager for Termux, macOS, and Linux — written in Go.</strong></p>
</div>

## Overview

Mux-NF v2.0.0 is a memory-safe, single-binary Nerd Font manager built with **Go** and the **Charmbracelet** TUI ecosystem (`bubbletea`, `bubbles`, and `lipgloss`). Wrapped in a Tokyo Night aesthetic, it starts in tens of milliseconds even on Termux, keeps a small memory footprint, and needs no Node.js runtime or `node_modules`.

## Features

- **Single Native Binary:** Compiles to one self-contained executable — no runtime dependencies.
- **Memory-Safe Streaming:** Downloads archives to disk through a `.part` file, then extracts only `.ttf`/`.otf` entries via Go's `archive/zip`. Archives are never fully loaded into RAM.
- **Interactive TUI (alternate screen):**
  - Header with version, platform (`Termux` / `macOS` / `Linux`), user label, and live online/offline status.
  - Searchable multi-select font list with virtual scrolling and cached indicators (`(cached) ✓`).
  - Install new fonts or instantly switch the active font from the local cache.
  - **(Termux only)** When an archive contains several `.ttf`/`.otf` faces, pick exactly which file to apply as the active Termux font; the recommended regular face is preselected.
  - Live download/installation progress, with a separate scrollable panel that streams the extracted font files (newest at the bottom). The `Downloading...` status uses a left-to-right glowing sweep with a fading trail, and shares the same animated treatment with distinct states: **Offline** (amber reverse sweep), **Disk full** (red alarm blink with space needed vs. free), **Low memory** (magenta pulse with a clear reason), and **Error** (fast red sweep, always with an understandable reason). Failures keep the real cause visible instead of hiding it behind a generic "failed".
  - Scrollable, colorized activity log viewer.
  - Profile backup & restore (list of cached fonts in `config.json`).
- **Resilient Fetching:** If GitHub is unreachable or the API rate limit (`403`) is hit, Mux-NF falls back to the release page HTML, then to locally cached `.zip` archives (offline mode).
- **Headless CLI Mode:** Scriptable, non-interactive font installation for automation.

## Requirements

- **Go 1.27 or newer** (only needed to build; the installer compiles from source).
- **git** (used by the installer).
- **C toolchain / cgo** when building on Termux — required for DNS (see below).
- A terminal with 256-color support for the TUI.

## Installation

### One-line Installer

```bash
curl -fsSL https://mux-nf.razael-fox.my.id/install | bash
```

The installer clones the repository, compiles the Go binary, and installs it to:

- **Termux:** `$PREFIX/bin/mux-nf` (installs Go and Git automatically via `pkg`/`pacman` if missing).
- **Linux/macOS:** `/usr/local/bin/mux-nf` if writable, otherwise `~/.local/bin/mux-nf`. Go and Git must already be installed.

> **Fallback:** Install directly from GitHub:
> ```bash
> curl -fsSL https://raw.githubusercontent.com/Razael-Fox/Mux-NF/main/install.sh | bash
> ```

> **Note:** Until the Go rewrite is merged into `main`, build it from the `go-version` branch:
> ```bash
> git clone -b go-version https://github.com/Razael-Fox/Mux-NF.git
> cd Mux-NF
> go build -trimpath -ldflags="-s -w" -o mux-nf .
> ./mux-nf
> ```

### Build from Source

```bash
git clone https://github.com/Razael-Fox/Mux-NF.git
cd Mux-NF
go build -trimpath -ldflags="-s -w" -o mux-nf .
```

Move the binary somewhere on your `PATH` (for example `~/bin` or `$PREFIX/bin` on Termux).

> **Termux/Android:** keep cgo enabled (the default). Do **not** build with `CGO_ENABLED=0`: Android has no `/etc/resolv.conf`, so Go's pure-Go DNS resolver fails and the app reports "offline" even with working Wi-Fi. Building on Termux requires the C toolchain (`pkg install clang`).

### Cross-Compilation

The project builds without cgo, so `CGO_ENABLED=0` produces static binaries for desktop targets:

```bash
CGO_ENABLED=0 GOOS=linux  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-arm64 .
CGO_ENABLED=0 GOOS=linux  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-amd64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-amd64 .
```

On Termux, build natively with cgo enabled (the default) instead of cross-compiling.

### Automated multi-OS releases (GitHub Actions)

`.github/workflows/release.yml` triggers on **any commit push** (and **Run workflow**):

- **Version number is `VERSION`** (repo root, semver `X.Y.Z`), set **manually** per change; the workflow validates it and stamps `main.Version`. It is **not** auto-created/bumped.
- **Pushes to `main`** → stable **release**: `vMAJOR.MINOR.PATCH` from `VERSION`, marked *latest*, not pre-release.
- **Pushes to any non-`main` branch** → **pre-release / beta**: `vX.Y.Z-beta.<sha>` (number from `VERSION`), marked *pre-release*, not *latest*.
- **Changelog** auto-generated from commits since the last stable tag: each commit message linked to its commit hash.
- **Multi-OS, no cgo** (`CGO_ENABLED=0`, static, `-X main.Version=...`): **linux** amd64/arm64, **darwin** amd64/arm64, **windows** amd64/arm64.
- **Dedicated Termux/Android target built WITH cgo** (`CGO_ENABLED=1`, `GOOS=android GOARCH=arm64`, Android NDK clang) as `mux-nf-termux-android-arm64`, because Android lacks `/etc/resolv.conf`. This cannot be produced with `CGO_ENABLED=0`.
- Creates the git tag + GitHub Release and attaches all binaries.

> **Caveats:** **main must contain the Go rewrite** for the build to succeed (`main` currently still holds the old TypeScript version on this remote). Windows output compiles but isn't a supported runtime target. The Termux artifact needs the NDK download to succeed and is produced by CI; locally you still build Termux natively with `pkg install clang`.

## Usage

### Interactive Mode

Run `mux-nf` without arguments to open the TUI menu:

```bash
mux-nf
```

Menu actions: **Install New Fonts**, **Switch Active Font**, **View Logs**, **Backup Profile**, **Restore Profile**, **Clear Cache**, and **Exit**. In the menu use `↑`/`↓` (or `j`/`k`) and `Enter`. In the font list, typing goes straight into the search box; use `↑`/`↓`, `PgUp`/`PgDn`, `Space` to toggle a selection, `Enter` to confirm, and `Esc` to go back. `Ctrl+C` quits.

### Headless CLI Mode

```bash
mux-nf --install FiraCode
mux-nf --font "FiraCode,JetBrainsMono"
mux-nf FiraCode Meslo JetBrainsMono
```

Font names are matched case-insensitively: exact name first, then `.zip` suffix, then prefix (so `Fira` matches `FiraCode.zip`).

| Option | Description |
| --- | --- |
| `-i, --install <list>` | Install one or more fonts (comma-separated) |
| `-f, --font <list>` | Alias for `--install` |
| `-c, --cache`, `--clear` | Clear the font cache before proceeding |
| `-v, --version` | Print version and exit |
| `-h, --help` | Display help and exit |

Both `--install=<list>` and `--font=<list>` forms are accepted. Bare arguments are treated as font names. Exit codes: `0` success, `1` runtime failure, `2` invalid arguments.

### Termux: Choosing the Active Font File

Termux can only activate a single font at a time (`~/.termux/font.ttf`). When you install an archive that contains more than one `.ttf`/`.otf` face, Mux-NF pauses and shows a picker with every font file in the archive:

- The regular face is preselected and marked `(recommended)`.
- Use `↑`/`↓` (or `j`/`k`), `PgUp`/`PgDn`, then `Enter` to apply the highlighted file.
- `Esc` cancels the installation and returns to the previous screen (e.g. font selection), not necessarily the main menu.

This picker never appears on macOS or Linux, where every font file in the archive is installed. Without an interactive terminal (headless `--install`), Mux-NF still applies the recommended regular face automatically.

During extraction, the extracted `.ttf`/`.otf` files stream into a dedicated bordered panel that scrolls upward as new files are processed, so it never overlaps the progress or queue UI.

### Authentication (optional but recommended)

GitHub limits unauthenticated API requests to 60 per hour per IP — shared or mobile networks can hit this quickly. Mux-NF handles that automatically (release page, then cached fonts), but a token avoids the limit entirely. Resolution order:

1. `GITHUB_TOKEN`
2. `GH_TOKEN`
3. `gh auth token` — automatic if the GitHub CLI is installed and logged in

```bash
gh auth login
# or
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
```

The token is looked up once per run. It is only used for GitHub API requests and never written to disk by Mux-NF.

### Paths

| | Termux | macOS | Linux |
| --- | --- | --- | --- |
| Installed font | `~/.termux/font.ttf` (single active font) | `~/Library/Fonts/NerdFonts` | `~/.local/share/fonts/NerdFonts` |
| Download cache | `~/.termux/fonts_cache` | `~/.cache/mux-nf` | `~/.cache/mux-nf` |
| Log file | `~/.mux-nf/logs.txt` | `~/.config/mux-nf/logs.txt` | `~/.config/mux-nf/logs.txt` |
| Profile config | `~/.mux-nf/config.json` | `~/.config/mux-nf/config.json` | `~/.config/mux-nf/config.json` |

On Termux, installing a font replaces `~/.termux/font.ttf` and runs `termux-reload-settings` automatically. On Linux, `fc-cache -f` is refreshed after installation.

## Development

```bash
go test ./...
go vet ./...
go build -o mux-nf .
```

The GitHub client has unit tests that do not touch the network. A live check can be run manually by calling `github.FetchFonts` against a temporary cache directory.

## Tech Stack

- [Go](https://go.dev/) — `net/http`, `archive/zip`, `os/exec`
- [Bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) — `textinput`, `spinner`, `viewport`
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Tokyo Night styling

## Troubleshooting

### The header shows "offline" but Wi-Fi works

On Termux this usually means the binary was built with `CGO_ENABLED=0`. Android has no `/etc/resolv.conf`, so Go's pure-Go resolver cannot resolve `api.github.com`. Rebuild with cgo enabled (the default):

```bash
go build -trimpath -ldflags="-s -w" -o mux-nf .
```

Confirm your network separately with `curl -I https://api.github.com`.

### GitHub API returns 403

The unauthenticated quota (60 requests/hour per IP) is exhausted. Mux-NF falls back automatically; to restore the higher limit, run `gh auth login` or set `GITHUB_TOKEN`.

## License

[MIT](LICENSE) © 2026 razaeldotexe

## Credits

Built by [Razael](https://github.com/Razael-Fox).
