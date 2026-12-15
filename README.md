<p align="center">
  <br>
  <a href="https://github.com/Razael-Fox/Mux-NF"><img src="https://img.shields.io/github/v/release/Razael-Fox/Mux-NF?include_prereleases" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/Razael-Fox/Mux-NF" alt="License"></a>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/go-1.27%2B-00ADD8" alt="Go"></a>
  <a href="https://makeapullrequest.com"><img src="https://img.shields.io/badge/PRs-welcome-brightgreen.svg" alt="PRs welcome"></a>
  <br>
  <a href="#install"><img src="https://img.shields.io/badge/os-termux-yellow" alt="Termux"></a>
  <a href="#install"><img src="https://img.shields.io/badge/os-linux-brightgreen" alt="Linux"></a>
  <a href="#install"><img src="https://img.shields.io/badge/os-macos-brightgreen" alt="macOS"></a>
</p>

<h1 align="center">Mux-NF</h1>

<h3 align="center">
A Blazing-Fast Interactive CLI Nerd Font Manager for Termux, macOS, and Linux — written in Go.
</h3>

<p align="center">
  <strong>Mux-NF v2.0.0</strong> is a memory-safe, single-binary Nerd Font manager built with
  <a href="https://go.dev">Go</a> and the <a href="https://charm.sh">Charmbracelet</a> TUI ecosystem
  (<code>bubbletea</code>, <code>bubbles</code>, <code>lipgloss</code>).
  Wrapped in a Tokyo Night aesthetic, it starts in tens of milliseconds even on Termux,
  keeps a small memory footprint, and needs no Node.js runtime or <code>node_modules</code>.
</p>

## Table of Contents

- [Features](#features)
- [Requirements](#requirements)
- [Install](#install)
  - [One-line Installer](#one-line-installer)
  - [Fallback](#fallback)
  - [Build from Source](#build-from-source)
  - [Cross-Compilation](#cross-compilation)
- [Uninstall](#uninstall)
- [Usage](#usage)
  - [Interactive Mode](#interactive-mode)
  - [Patching the active font (Nerd Fonts)](#patching-the-active-font-nerd-fonts)
  - [Navigation](#navigation)
  - [Headless CLI Mode](#headless-cli-mode)
  - [Termux: Choosing the Active Font File](#termux-choosing-the-active-font-file)
  - [Authentication](#authentication)
  - [Paths](#paths)
- [Automated Multi-OS Releases](#automated-multi-os-releases)
- [Development](#development)
- [Tech Stack](#tech-stack)
- [Troubleshooting](#troubleshooting)
- [License](#license)
- [Credits](#credits)

## Features

- **Single Native Binary:** Compiles to one self-contained executable — no runtime dependencies.
- **Memory-Safe Streaming:** Downloads archives to disk through a `.part` file, then extracts only `.ttf`/`.otf` entries via Go's `archive/zip`. Archives are never fully loaded into RAM.
- **Interactive TUI (alternate screen):**
  - Header with version, platform (`Termux` / `macOS` / `Linux`), user label, and live online/offline status.
  - Searchable multi-select font list with virtual scrolling and cached indicators (`(cached) ✓`).
  - Install new fonts or instantly switch the active font from the local cache.
  - **Dynamic navigation:** a shared handler returns `Esc`/cancel to the screen you came from, not always the main menu.
  - **(Termux only)** When an archive contains several `.ttf`/`.otf` faces, pick exactly which file to apply as the active Termux font; the recommended regular face is preselected.
  - Live download/installation progress, with a separate scrollable panel that streams the extracted font files (newest at the bottom). The `Downloading...` status uses a left-to-right glowing sweep with a fading trail, and shares the same animated treatment with distinct states: **Offline** (amber reverse sweep), **Disk full** (red alarm blink with space needed vs. free), **Low memory** (magenta pulse with a clear reason), and **Error** (fast red sweep, always with an understandable reason). Failures keep the real cause visible instead of hiding it behind a generic "failed".
  - Scrollable, colorized activity log viewer.
  - Profile backup & restore (list of cached fonts in `config.json`).
- **Patch Font (Nerd Fonts):** Patch the active font with Nerd Font glyphs using the bundled Nerd Fonts `font-patcher` script, then reinstall the patched result. See [Patching the active font (Nerd Fonts)](#patching-the-active-font-nerd-fonts).
- **Resilient Fetching:** If GitHub is unreachable or the API rate limit (`403`) is hit, Mux-NF falls back to the release page HTML, then to locally cached `.zip` archives (offline mode).
- **Headless CLI Mode:** Scriptable, non-interactive font installation for automation.

## Requirements

- The one-line installer only needs **`curl` or `wget`**; it downloads a prebuilt binary (no Go, no git, no compilation). Supported platforms: Termux (android-arm64), Linux (amd64/arm64), macOS (amd64/arm64).
- **Go 1.27 or newer** — only needed to [build from source](#build-from-source).
- **git** — only needed to clone the repository when building from source.
- **C toolchain / cgo** when building on Termux from source — required for DNS (see [Troubleshooting](#troubleshooting)). The prebuilt `mux-nf-termux-android-arm64` artifact is already built with cgo.
- A terminal with 256-color support for the TUI.
- **FontForge with Python support** (optional, for **Patch Font (Nerd Fonts)**) — `fontforge` must be on `PATH`, and `fontforge -c "import fontforge, psMat"` must succeed. Supported on macOS/Linux with FontForge + Python support (for example `fontforge` and `python-fontforge`). Termux's `fontforge` build currently lacks Python support, so patching reports a clear unsupported error there.

## Install

### One-line Installer

```sh
curl -fsSL https://mux-nf.razael-fox.my.id/install | bash
```

The installer **auto-detects your platform**, downloads the matching prebuilt binary from **GitHub Releases** (**latest stable release** by default; no Go/git/compilation), installs it to **`~/.mux-nf/bin/mux-nf`**, and **registers `~/.mux-nf/bin` on your `PATH`** (adds an `export PATH=...` line to your shell rc and, on Termux, `$PREFIX/etc/profile.d/mux-nf.sh`). Restart your shell or `source` your rc file if `mux-nf` isn't found immediately.

Detected assets (see [Automated Multi-OS Releases](#automated-multi-os-releases)): `mux-nf-termux-android-arm64`, `mux-nf-linux-{amd64,arm64}`, `mux-nf-darwin-{amd64,arm64}` (Windows artifacts are published but not an officially supported runtime).

Overrides: `MUX_NF_VERSION` (pin a release tag instead of latest), `MUX_NF_INSTALL_DIR`, `MUX_NF_REPO`, `MUX_NF_TOKEN` (or `GITHUB_TOKEN`/`GH_TOKEN`).

**Migrating from V1 (TypeScript/NodeJS):** if you previously installed Mux-NF V1 (cloned into `~/.mux-nf`, registered with `npm link`, required Node.js), just run the latest installer once — **no separate reinstall or uninstall needed**. The installer auto-detects a V1 install, removes V1's globally `npm link`ed `mux-nf`, installs the V2 (Go) binary to `~/.mux-nf/bin/mux-nf`, and puts `~/.mux-nf/bin` first on `PATH`. Nothing you own is deleted: `~/.mux-nf/config.json`, `~/.mux-nf/logs.txt`, font caches, and installed fonts are preserved (V1-only fields such as `activeProfile` are simply ignored). Node.js is no longer required. Any cached V1 `node_modules`/`dist` are left in place but unused; you can remove them manually. (Back up `~/.mux-nf/config.json` first if you want extra safety.)

**Pre-release:** pass `--pre-release` to install the **latest pre-release (beta)** instead of the latest stable release. Because the installer is piped to `bash`, forward the argument with `-s --`:

```sh
curl -fsSL https://mux-nf.razael-fox.my.id/install | bash -s -- --pre-release
```

<details>
<summary><b>Termux (Android)</b></summary>

On Termux, keep cgo enabled (the default). Do **not** build with `CGO_ENABLED=0`: Android has no `/etc/resolv.conf`, so Go's pure-Go DNS resolver fails and the app reports "offline" even with working Wi-Fi. Building on Termux requires the C toolchain:

```sh
pkg install clang
```

The prebuilt CI artifact `mux-nf-termux-android-arm64` is built **with** cgo + the Android NDK.

</details>

### Fallback

Install directly from GitHub:

```sh
curl -fsSL https://raw.githubusercontent.com/Razael-Fox/Mux-NF/main/install.sh | bash
```

### Build from Source

```sh
git clone https://github.com/Razael-Fox/Mux-NF.git
cd Mux-NF
go build -trimpath -ldflags="-s -w" -o mux-nf .
```

Move the binary somewhere on your `PATH` (for example `~/bin` or `$PREFIX/bin` on Termux).

### Cross-Compilation

The project builds without cgo, so `CGO_ENABLED=0` produces static binaries for desktop targets:

```sh
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-arm64 .
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-amd64 .
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-arm64 .
CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-amd64 .
```

On Termux, build natively with cgo enabled (the default) instead of cross-compiling.

## Uninstall

Use the built-in uninstaller (no downloader, Go, git, or network needed):

```sh
# downloaded installer
bash install.sh uninstall

# piped installer
curl -fsSL https://mux-nf.razael-fox.my.id/install | bash -s -- uninstall
```

Add `--yes` (or `-y`) to skip the `y/N` confirmation: `bash install.sh uninstall --yes` / `curl -fsSL https://mux-nf.razael-fox.my.id/install | bash -s -- uninstall --yes`. It prints what will be removed first, and aborts safely (nothing removed, exit 0) if you decline or no tty is available without `--yes`. Honors `MUX_NF_INSTALL_DIR` (default `~/.mux-nf/bin`); `PREFIX` is honored on Termux.

It removes:

- the `mux-nf` binary (`mux-nf.exe` on Windows) and leftover `mux-nf*.download.*` temps in the install dir (removed only if empty; custom install dirs are not force-removed)
- Mux-NF PATH registration lines in `~/.bashrc`, `~/.zshrc`, `~/.profile`, and Termux `$PREFIX/etc/profile.d/mux-nf.sh`
- data dirs: `~/.mux-nf` (entirely: config, logs, cache, V1 TypeScript clone + node_modules, bin), `~/.config/mux-nf`, `~/.cache/mux-nf`, `~/.termux/fonts_cache`
- a global V1 `mux-nf` npm package if present

Installed Nerd Fonts are **not** removed. Restart your shell (or run `hash -r`) afterwards to clear cached PATH lookups.

## Usage

### Interactive Mode

Run `mux-nf` without arguments to open the TUI menu:

```sh
mux-nf
```

Menu actions: **Install New Fonts**, **Switch Active Font**, **Patch Font (Nerd Fonts)**, **View Logs**, **Backup Profile**, **Restore Profile**, **Import Backup**, **Clear Cache**, **Check for Updates**, and **Exit**.

**Backup Profile** exports selected font faces (a specific `.ttf`/`.otf`, not a whole archive) as a portable zip in a folder you choose, so the backup survives clearing Termux app data. **Import Backup** applies faces from such a zip.

### Patching the active font (Nerd Fonts)

**Patch Font (Nerd Fonts)** patches the active font with Nerd Font glyphs and reinstalls the patched result.

- **Script location.** Mux-NF looks for the bundled `font-patcher` script in this order: `$MUX_NF_PATCH_DIR/font-patcher`, then `<directory of the mux-nf executable>/patch/font-patcher`, then `./patch/font-patcher`. The `patch/` script tree ships in this repository, but release binaries do not include it. If you run an installed/prebuilt binary (for example from the one-line installer), set `MUX_NF_PATCH_DIR` to a directory that contains the `font-patcher` script and its `src/`/`bin/` data.
- **Requirements.** `fontforge` must be on `PATH`, and `fontforge -c "import fontforge, psMat"` must succeed (FontForge with Python support). This works on macOS/Linux with FontForge + Python support; Termux's `fontforge` build lacks Python support, so patching reports a clear unsupported error there.
- **Which fonts are patched.** On Termux, Mux-NF patches the active `~/.termux/font.ttf`. On macOS/Linux, it patches every `.ttf`/`.otf` in the font directory and skips files whose name already contains `Nerd`.
- **Cancel.** `Esc` or `Ctrl+C` cancels an in-flight patch. Mux-NF waits for the `fontforge` process to exit before cleaning up temporary files.

#### Patching on Termux with proot-distro

Termux's `fontforge` build currently lacks Python support, so the bundled patcher cannot run directly on Termux. As a workaround, you can run the patcher inside a Debian userspace container with `proot-distro`:

1. Install and enter the container:

   ```sh
   pkg install proot-distro
   proot-distro install debian
   proot-distro login debian
   ```

2. Inside the container, install FontForge with Python support:

   ```sh
   apt update && apt install -y fontforge python3-fontforge
   ```

   If `apt update` fails inside the container with `Temporary failure resolving 'deb.debian.org'` (DNS over UDP from the container can be blocked by the network), first try setting a reachable resolver inside the container:

   ```sh
   printf 'nameserver 1.1.1.1\n' > /etc/resolv.conf
   ```

   If resolution still fails (UDP/53 blocked), resolve the host on Termux and add it to the container's `/etc/hosts`, then retry (TCP from the container still works even when DNS is blocked):

   ```sh
   # in Termux:
   curl -s -w 'IP:%{remote_ip}' https://deb.debian.org | tail -1
   # inside the container (use the IP printed above):
   echo "<ip> deb.debian.org" >> /etc/hosts
   echo "<security-ip> security.debian.org" >> /etc/hosts
   apt-get update
   ```

3. Run the patcher against a font file that is reachable from the container. Termux storage is available inside `proot-distro` (after `termux-setup-storage`, under `/sdcard`), or you can copy the font into your Termux home, which `proot-distro` shares. Write the patched output to a directory you can read from Termux:

   ```sh
   fontforge --script <path-to-font-patcher> --complete --quiet --outputdir /out <Font.ttf>
   ```

   Use the patch script tree shipped in this repository (`patch/`) or point `MUX_NF_PATCH_DIR` at a directory that contains `font-patcher` and its `src/`/`bin/` data.

4. Exit the container (`exit`), then install the patched `.ttf` with Mux-NF, or copy it to `~/.termux/font.ttf` and run `termux-reload-settings`.

This method was verified on Termux (Android) by patching a font with the bundled script.

Note: the container is a full glibc Debian userspace (several hundred MB). Patching on a desktop machine and copying the resulting `.ttf` to Termux also works.

### Navigation

In the menu use `↑`/`↓` (or `j`/`k`, `Home`/`End`) and `Enter`; `q` quits. In the font list use `↑`/`↓` (or `k`/`j` while search is closed), `PgUp`/`PgDn`, `Home`/`End`, `Space` to toggle a selection, `Enter` to confirm, and `Esc` to go back. Press `/` to reveal the search box (then `j`/`k` type into it); `Esc` closes search and clears the filter first.

**Back/cancel is dynamic.** `Esc` cancels the current action and returns to the screen you opened it from (e.g. cancelling a download returns to font selection, not always the main menu); the same rule applies on every page. In confirmations `Esc` chooses the safe option (**No** / **Later**). `Ctrl+C` quits.

**Accessibility settings.** Set `NO_COLOR=1` (or a `TERM=dumb` terminal) to disable colors, and `MUX_NF_REDUCED_MOTION=1` to stop status animations, marquees, spinners, and the blinking cursor.

### Headless CLI Mode

```sh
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
| `--faces [list]` | List cached faces with sizes, or filter the faces used by `--backup`/`--import` |
| `--backup [--out DIR]` | Export selected faces to a backup zip (defaults to the last used folder) |
| `--import FILE` | Apply faces from a backup zip |
| `--json` | Machine-readable output for `--faces`, `--backup`, `--import` |
| `--yes` | Skip prompts; required when stdin is not a terminal |
| `-u, --update` | Update mux-nf to the latest GitHub release |
| `--check-update` | Print whether a newer version is available and exit |
| `-v, --version` | Print version and exit |
| `-h, --help` | Display help and exit |

Both `--install=<list>` and `--font=<list>` forms are accepted. Bare arguments are treated as font names.

Backup examples:

```sh
mux-nf --faces
mux-nf --backup --out /sdcard/Download/mux-nf-backup
mux-nf --backup --faces FiraCodeNerdFont-Regular.ttf --out /sdcard/Download/mux-nf-backup --yes
mux-nf --import /sdcard/Download/mux-nf-backup/mux-nf-backup-20261209-1245.zip --yes
```

**Exit codes:** `0` success, `1` runtime failure, `2` invalid arguments, `3` not found, `4` permission denied, `78` unreadable `config.json`.

### Updating

Mux-NF checks GitHub Releases in the background every time the TUI starts and shows a banner when a newer release exists; **Check for Updates** in the menu installs it after confirmation. The channel follows the installed build: a stable build tracks the latest stable release, while a pre-release build (`vX.Y.Z-beta.<sha>`) tracks the newest pre-release. From a script:

```sh
mux-nf --check-update   # report only
mux-nf --update         # download and replace the running binary
```

The updater downloads the release artifact for your platform next to the executable, verifies its SHA-256 digest when GitHub provides one, and renames it into place atomically. Restart `mux-nf` afterwards. Self-update is not supported on Windows; reinstall with `install.sh` there.

### Termux: Choosing the Active Font File

Termux can only activate a single font at a time (`~/.termux/font.ttf`). When you install an archive that contains more than one `.ttf`/`.otf` face, Mux-NF pauses and shows a picker with every font file in the archive:

- The regular face is preselected and marked `(recommended)`.
- Use `↑`/`↓` (or `j`/`k`), `PgUp`/`PgDn`, then `Enter` to apply the highlighted file.
- `Esc` cancels the installation and returns to the previous screen (e.g. font selection), not necessarily the main menu.

This picker never appears on macOS or Linux, where every font file in the archive is installed. Without an interactive terminal (headless `--install`), Mux-NF still applies the recommended regular face automatically.

During extraction, the extracted `.ttf`/`.otf` files stream into a dedicated bordered panel that scrolls upward as new files are processed, so it never overlaps the progress or queue UI.

### Authentication

GitHub limits unauthenticated API requests to 60 per hour per IP — shared or mobile networks can hit this quickly. Mux-NF handles that automatically (release page, then cached fonts), but a token avoids the limit entirely. Resolution order:

1. `GITHUB_TOKEN`
2. `GH_TOKEN`
3. `gh auth token` — automatic if the GitHub CLI is installed and logged in

```sh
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

## Automated Multi-OS Releases

`.github/workflows/release.yml` triggers on **any commit push** (and **Run workflow**):

- **Version number is `VERSION`** (repo root, semver `X.Y.Z`), set **manually once per release cycle** (the number counts releases, not changes inside one); the workflow validates it and stamps `main.Version`. It is **not** auto-created/bumped.
- **Pushes to `main`** → stable **release**: `vMAJOR.MINOR.PATCH` from `VERSION`, marked *latest*, not pre-release.
- **Pushes to any non-`main` branch** → **pre-release / beta**: `vX.Y.Z-beta.<sha>`, marked *pre-release*, not *latest*.
- **Changelog** auto-generated from commits since the last stable tag: each commit message linked to its commit hash.
- **Multi-OS, no cgo** (`CGO_ENABLED=0`, static, `-X main.Version=...`): **linux** amd64/arm64, **darwin** amd64/arm64, **windows** amd64/arm64.
- **Dedicated Termux/Android target built WITH cgo** (`CGO_ENABLED=1`, `GOOS=android GOARCH=arm64`, Android NDK clang) as `mux-nf-termux-android-arm64`, because Android lacks `/etc/resolv.conf`. This cannot be produced with `CGO_ENABLED=0`.
- Creates the git tag + GitHub Release and attaches all binaries.

> **Caveats:** **main must contain the Go rewrite** for the build to succeed (`main` now holds the Go rewrite; `v2` mirrors it). Windows output compiles but isn't a supported runtime target. The Termux artifact needs the NDK download to succeed and is produced by CI; locally you still build Termux natively with `pkg install clang`.

## Development

```sh
go test ./...
go vet ./...
go build -o mux-nf .
```

The GitHub client has unit tests that do not touch the network. A live check can be run manually by calling `github.FetchFonts` against a temporary cache directory.

## Tech Stack

- [Go](https://go.dev) — `net/http`, `archive/zip`, `os/exec`
- [Bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) — `textinput`, `spinner`, `viewport`
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Tokyo Night styling

## Troubleshooting

<details>
<summary><b>The header shows "offline" but Wi-Fi works</b></summary>

On Termux this usually means the binary was built with `CGO_ENABLED=0`. Android has no `/etc/resolv.conf`, so Go's pure-Go resolver cannot resolve `api.github.com`. Rebuild with cgo enabled (the default):

```sh
go build -trimpath -ldflags="-s -w" -o mux-nf .
```

Confirm your network separately with `curl -I https://api.github.com`.

</details>

<details>
<summary><b>GitHub API returns 403</b></summary>

The unauthenticated quota (60 requests/hour per IP) is exhausted. Mux-NF falls back automatically; to restore the higher limit, run `gh auth login` or set `GITHUB_TOKEN`.

</details>

## License

[MIT](LICENSE) © 2026 razaeldotexe

## Credits

Built by [Razael](https://github.com/Razael-Fox).
