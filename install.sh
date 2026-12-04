#!/usr/bin/env bash
# ===============================================================
# Mux-NF Manager - Installer Script
# Host this file at: https://mux-nf.razael-fox.my.id/install
#
# Detects the current platform, downloads the matching prebuilt
# binary from GitHub Releases, installs it to:
#     ~/.mux-nf/bin/mux-nf
# and registers that directory on your PATH.
#
# No Go toolchain, no git, no compilation required.
#
# Env overrides:
#   --pre-release        install latest pre-release instead of latest stable release
#   MUX_NF_VERSION       release tag to install (default: latest stable)
#   MUX_NF_INSTALL_DIR   install directory (default: ~/.mux-nf/bin)
#   MUX_NF_REPO          owner/repo (default: Razael-Fox/Mux-NF)
#   MUX_NF_TOKEN         GitHub token for API rate limits (or GITHUB_TOKEN/GH_TOKEN)
# ===============================================================

set -euo pipefail

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { printf '%b\n' "${BLUE}[*]${NC} $*"; }
ok()    { printf '%b\n' "${GREEN}[+]${NC} $*"; }
warn()  { printf '%b\n' "${YELLOW}[!]${NC} $*"; }
fail()  { printf '%b\n' "${RED}[x]${NC} $*" >&2; exit 1; }

printf '%b\n' "${BLUE}=======================================${NC}"
printf '%b\n' "${GREEN}   Mux-NF Manager Installer${NC}"
printf '%b\n' "${BLUE}=======================================${NC}"

# ---------------------------------------------------------------
# Arguments: --pre-release -> latest pre-release; none -> latest release.
# ---------------------------------------------------------------
PRE_RELEASE=false
UNINSTALL=false
ASSUME_YES=false
while [ $# -gt 0 ]; do
  case "$1" in
    --pre-release) PRE_RELEASE=true ;;
    --pre-release=*) PRE_RELEASE=true ;;
    uninstall) UNINSTALL=true ;;
    --yes|-y) ASSUME_YES=true ;;
    -h|--help)
      cat <<USAGE
Mux-NF installer

Usage:
  curl -fsSL https://mux-nf.razael-fox.my.id/install | bash [-s -- [options]]
  bash install.sh [options]              Install the latest (stable) release.
  bash install.sh uninstall [--yes]      Uninstall Mux-NF (binary, PATH entries, data; fonts kept).
  curl -fsSL https://mux-nf.razael-fox.my.id/install | bash -s -- uninstall [--yes]
                                         Uninstall via the piped installer.

Options:
  --pre-release    Install the latest pre-release (beta) instead of the latest stable release.
                   Example: curl -fsSL https://mux-nf.razael-fox.my.id/install | bash -s -- --pre-release
  uninstall        Remove the mux-nf binary, Mux-NF PATH registration, and data directories.
                   No downloader, Go, git, or network access is needed. Installed Nerd Fonts are kept.
  --yes, -y        With uninstall: skip the confirmation prompt. Without it, asks y/N
                   (answer read from /dev/tty if readable, else stdin; no tty -> aborts safely).
  (none)           Install the latest (stable) release.

Uninstall honors MUX_NF_INSTALL_DIR (default ~/.mux-nf/bin); PREFIX is honored on Termux.

Environment overrides:
  MUX_NF_VERSION, MUX_NF_INSTALL_DIR, MUX_NF_REPO, MUX_NF_TOKEN, GITHUB_TOKEN, GH_TOKEN
USAGE
      exit 0 ;;
    *) warn "Ignoring unknown argument: $1" ;;
  esac
  shift
done

REPO="${MUX_NF_REPO:-Razael-Fox/Mux-NF}"
REPO_URL="https://github.com/${REPO}"
BIN_NAME="mux-nf"
INSTALL_DIR="${MUX_NF_INSTALL_DIR:-${HOME}/.mux-nf/bin}"
VERSION="${MUX_NF_VERSION:-latest}"

# ---------------------------------------------------------------
# Uninstall. Short-circuits BEFORE platform/CPU detection,
# need_downloader, and any network access. No Go/git/downloader.
# ---------------------------------------------------------------
# strip_path_entry <rc-file>
# Remove Mux-NF PATH registration lines from a shell rc file:
#   - lines exactly matching "# Mux-NF"
#   - lines containing ".mux-nf/bin"
#   - lines containing the literal install dir (value of $INSTALL_DIR,
#     plus literal "$INSTALL_DIR" / "${INSTALL_DIR}" text)
# Portable awk + temp file + mv (no GNU sed -i). Literal matching via
# index(), not regex. Files without a match are left untouched.
# Silently skipped if the file is absent.
strip_path_entry() {
  local rc="$1" tmp
  [ -f "$rc" ] || return 0
  tmp="${rc}.mux-nf.$$"
  if awk -v insdir="$INSTALL_DIR" '
      function is_mux(line) {
        if (line == "# Mux-NF") return 1
        if (index(line, ".mux-nf/bin") > 0) return 1
        if (insdir != "" && index(line, insdir) > 0) return 1
        if (index(line, "$INSTALL_DIR") > 0) return 1
        if (index(line, "${INSTALL_DIR}") > 0) return 1
        return 0
      }
      {
        if (is_mux($0)) { changed=1; next }
        print
      }
      END { exit !changed }
    ' "$rc" > "$tmp" 2>/dev/null; then
    mv "$tmp" "$rc" 2>/dev/null || { rm -f "$tmp" 2>/dev/null || true; }
  else
    rm -f "$tmp" 2>/dev/null || true
  fi
}

# uninstall_mux_nf: remove binary, PATH registration, and data dirs.
# Does NOT remove installed Nerd Fonts. Respects MUX_NF_INSTALL_DIR
# (default ~/.mux-nf/bin); honors PREFIX for the Termux profile.d script.
uninstall_mux_nf() {
  local mux_home="${HOME}/.mux-nf" rc answer

  printf '%b\n' "${BLUE}---------------------------------------${NC}"
  info "Uninstalling Mux-NF"
  info "The following will be removed:"
  printf '  - binary: %s\n' "${INSTALL_DIR}/mux-nf" "${INSTALL_DIR}/mux-nf.exe"
  printf '  - leftover temp files: %s\n' "${INSTALL_DIR}/mux-nf*.download.*"
  printf '  - install directory: %s (only if empty; custom dirs are not force-removed)\n' "$INSTALL_DIR"
  printf '  - data directory: %s (entirely: config, logs, cache, V1 TypeScript clone + node_modules, bin)\n' "$mux_home"
  printf '  - data directory: %s\n' "${HOME}/.config/mux-nf"
  printf '  - data directory: %s\n' "${HOME}/.cache/mux-nf"
  printf '  - font download cache: %s\n' "${HOME}/.termux/fonts_cache"
  printf '  - Mux-NF PATH registration lines in: %s\n' "${HOME}/.bashrc" "${HOME}/.zshrc" "${HOME}/.profile"
  if [ -n "${PREFIX:-}" ]; then
    printf '  - Termux PATH script: %s\n' "${PREFIX}/etc/profile.d/mux-nf.sh"
  fi
  printf '  - global npm package mux-nf (V1 remnant, if npm is available)\n'
  warn "Installed Nerd Fonts are NOT removed (e.g. ~/.termux/fonts, ~/.fonts, ~/.local/share/fonts, ~/Library/Fonts)."
  printf '\n'

  # Confirmation unless --yes/-y. Answer read from /dev/tty if readable,
  # else stdin. Only y / Y / yes proceed; anything else (or no answer,
  # or no tty) aborts safely with exit 0. Nothing has been removed yet.
  if [ "$ASSUME_YES" != true ]; then
    answer=""
    printf '%s' "Proceed with uninstall? [y/N] "
    if [ -r /dev/tty ]; then
      read -r answer 2>/dev/null < /dev/tty || true
    else
      read -r answer 2>/dev/null || true
    fi
    case "$answer" in
      y|Y|yes) : ;;
      *) info "Aborted. Nothing was removed."; exit 0 ;;
    esac
  fi

  # 1. Remove binary + leftover download temps; rmdir only if empty.
  rm -f "${INSTALL_DIR}/mux-nf" "${INSTALL_DIR}/mux-nf.exe"
  rm -f "${INSTALL_DIR}"/mux-nf*.download.* 2>/dev/null || true
  rmdir "$INSTALL_DIR" 2>/dev/null || true

  # 2. Remove PATH registration lines from common shell rc files.
  for rc in "${HOME}/.bashrc" "${HOME}/.zshrc" "${HOME}/.profile"; do
    strip_path_entry "$rc" || true
  done

  # 3. Termux system-wide PATH script.
  if [ -n "${PREFIX:-}" ] && [ -f "${PREFIX}/etc/profile.d/mux-nf.sh" ]; then
    rm -f "${PREFIX}/etc/profile.d/mux-nf.sh"
  fi

  # 4. Data directories (missing = noop; never touches installed fonts
  #    or ~/.termux/fonts, ~/.fonts, ~/.local/share/fonts, ~/Library/Fonts, $XDG_*).
  rm -rf "$mux_home" "${HOME}/.config/mux-nf" "${HOME}/.cache/mux-nf" "${HOME}/.termux/fonts_cache"

  # 5. V1 remnant: globally linked/registered npm package.
  if command -v npm >/dev/null 2>&1; then
    npm unlink -g mux-nf >/dev/null 2>&1 || npm rm -g mux-nf >/dev/null 2>&1 || true
  fi

  # Forget cached command lookups.
  hash -r 2>/dev/null || true

  printf '%b\n' "${GREEN}=======================================${NC}"
  ok "Mux-NF uninstalled."
  warn "Restart your shell (or run 'hash -r' / reset PATH) to clear cached command lookups."
  warn "Installed Nerd Fonts were not removed."
  exit 0
}

if [ "$UNINSTALL" = true ]; then
  uninstall_mux_nf
  exit 0
fi

# ---------------------------------------------------------------
# 1. Detect platform -> matching GitHub Release asset
# ---------------------------------------------------------------
UNAME_S="$(uname -s 2>/dev/null || echo unknown)"
UNAME_M="$(uname -m 2>/dev/null || echo unknown)"

# Termux (Android) detection.
IS_TERMUX=false
if [ -n "${TERMUX_VERSION:-}" ] || [ -d "/data/data/com.termux" ]; then
  IS_TERMUX=true
else
  case "${PREFIX:-}" in
    *com.termux*) IS_TERMUX=true ;;
  esac
fi

# CPU architecture -> release naming.
case "$UNAME_M" in
  x86_64|amd64)            ARCH="amd64" ;;
  aarch64|arm64)           ARCH="arm64" ;;
  *)                       fail "Unsupported CPU architecture: ${UNAME_M}. Prebuilt binaries are only published for amd64 and arm64." ;;
esac

# OS -> release naming + asset.
EXE_EXT=""
if [ "$IS_TERMUX" = true ]; then
  # The dedicated Termux/Android artifact is arm64-only.
  [ "$ARCH" = "arm64" ] || fail "Termux prebuilt binary is published for arm64 only; detected ${UNAME_M}."
  PLATFORM="Termux (android-arm64)"
  ASSET="mux-nf-termux-android-arm64"
else
  case "$UNAME_S" in
    Linux)  PLATFORM="Linux ${ARCH}";  ASSET="mux-nf-linux-${ARCH}" ;;
    Darwin) PLATFORM="macOS ${ARCH}";  ASSET="mux-nf-darwin-${ARCH}" ;;
    MINGW*|MSYS*|CYGWIN*|Windows_NT)
            PLATFORM="Windows ${ARCH}"; ASSET="mux-nf-windows-${ARCH}.exe"; EXE_EXT=".exe"
            warn "Windows output compiles in CI but is not an officially supported runtime target." ;;
    *)      fail "Unsupported operating system: ${UNAME_S}." ;;
  esac
fi

info "Detected platform: ${PLATFORM}"
info "Selected release asset: ${ASSET}"

BIN_NAME="${BIN_NAME}${EXE_EXT}"
BIN_PATH="${INSTALL_DIR}/${BIN_NAME}"

# ---------------------------------------------------------------
# 2. Requirements: a downloader + CA certs. No Go / git needed.
# ---------------------------------------------------------------
need_downloader() {
  if command -v curl >/dev/null 2>&1; then return 0; fi
  if command -v wget >/dev/null 2>&1; then return 0; fi
  fail "Neither curl nor wget was found. Please install one and retry."
}

# download <url> <dest-file>
download() {
  local url="$1" dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL ${AUTH_HEADER:+--header "$AUTH_HEADER"} "$url" -o "$dest"
  else
    wget -q ${AUTH_HEADER:+--header "$AUTH_HEADER"} "$url" -O "$dest"
  fi
}

# download_stdout <url>
download_stdout() {
  local url="$1"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL ${AUTH_HEADER:+--header "$AUTH_HEADER"} "$url"
  else
    wget -q ${AUTH_HEADER:+--header "$AUTH_HEADER"} "$url" -O -
  fi
}

AUTH_HEADER=""
TOKEN="${MUX_NF_TOKEN:-${GITHUB_TOKEN:-${GH_TOKEN:-}}}"
if [ -n "$TOKEN" ]; then
  AUTH_HEADER="Authorization: Bearer ${TOKEN}"
fi

need_downloader

# ---------------------------------------------------------------
# 3. Resolve the release tag from GitHub.
#    --pre-release -> latest pre-release; otherwise latest stable release.
#    An explicit MUX_NF_VERSION tag always wins.
# ---------------------------------------------------------------
first_tag() {
  grep -oE '"tag_name"[[:space:]]*:[[:space:]]*"[^"]+"' \
    | head -n1 \
    | sed -E 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/' \
    || true
}

latest_prerelease_tag() {
  local json="$1" tag=""
  if command -v jq >/dev/null 2>&1; then
    tag="$(printf '%s' "$json" \
      | jq -r 'map(select(.draft==false and .prerelease==true)) | .[0].tag_name // empty' 2>/dev/null || true)"
  fi
  if [ -z "$tag" ]; then
    # Fallback without jq: split per-release, keep non-draft pre-releases.
    tag="$(printf '%s' "$json" \
      | tr '}' '\n' \
      | grep '"prerelease"[[:space:]]*:[[:space:]]*true' \
      | grep '"draft"[[:space:]]*:[[:space:]]*false' \
      | first_tag || true)"
  fi
  printf '%s' "$tag"
}

if [ "$VERSION" != "latest" ]; then
  # Explicit pinned tag (e.g. MUX_NF_VERSION=v2.0.0 or vX.Y.Z-beta.<sha>).
  TAG="$VERSION"
elif [ "$PRE_RELEASE" = true ]; then
  info "Resolving latest pre-release from GitHub..."
  RELEASES_JSON="$(download_stdout "https://api.github.com/repos/${REPO}/releases?per_page=50")" \
    || fail "Failed to query GitHub Releases for ${REPO}."
  TAG="$(latest_prerelease_tag "$RELEASES_JSON")"
  [ -n "$TAG" ] || fail "Could not find a pre-release. Retry without --pre-release, or set MUX_NF_VERSION."
else
  info "Resolving latest release from GitHub..."
  RELEASE_JSON="$(download_stdout "https://api.github.com/repos/${REPO}/releases/latest")" \
    || fail "Failed to query GitHub Releases for ${REPO}."
  TAG="$(printf '%s' "$RELEASE_JSON" | first_tag)"
  [ -n "$TAG" ] || fail "Could not determine the latest release tag. Set MUX_NF_VERSION explicitly or try --pre-release."
fi

ASSET_URL="${REPO_URL}/releases/download/${TAG}/${ASSET}"
info "Release tag: ${TAG}"
info "Download URL: ${ASSET_URL}"

# ---------------------------------------------------------------
# 3b. Migration: existing V1 (TypeScript/NodeJS) install -> V2 (Go)
#     No reinstall needed: run this latest installer once. Nothing the
#     user owns is deleted (profile ~/.mux-nf/config.json, logs, caches,
#     installed fonts are preserved); only V1's Node wiring is removed.
# ---------------------------------------------------------------
migrate_from_v1() {
  local v1_home="${HOME}/.mux-nf" migrated=false

  # V1 cloned the TypeScript repo into ~/.mux-nf and registered `mux-nf`
  # globally via `npm link`; it required Node.js + node_modules.
  if [ -f "${v1_home}/package.json" ] || [ -d "${v1_home}/node_modules" ] \
     || [ -f "${v1_home}/tsconfig.json" ] || [ -d "${v1_home}/dist" ]; then
    migrated=true
  fi

  if command -v npm >/dev/null 2>&1; then
    if npm ls -g mux-nf >/dev/null 2>&1; then
      migrated=true
    fi
    # Remove V1's globally linked/registered `mux-nf` so it can't shadow V2.
    npm unlink -g mux-nf >/dev/null 2>&1 || npm rm -g mux-nf >/dev/null 2>&1 || true
  fi

  if [ "$migrated" = true ]; then
    ok "Detected a previous V1 (TypeScript/NodeJS) install; migrating to V2 (Go) in place."
    info "Your data is kept: ~/.mux-nf/config.json, ~/.mux-nf/logs.txt, font caches, and installed fonts are untouched."
    info "Node.js is no longer required by Mux-NF V2 (single Go binary)."
  fi
}

migrate_from_v1

# ---------------------------------------------------------------
# 4. Download the prebuilt binary -> ~/.mux-nf/bin/mux-nf
# ---------------------------------------------------------------
mkdir -p "$INSTALL_DIR"
TMP_FILE="${BIN_PATH}.download.$$"
cleanup() { rm -f "$TMP_FILE"; }
trap cleanup EXIT

info "Downloading ${ASSET}..."
download "$ASSET_URL" "$TMP_FILE" \
  || fail "Failed to download ${ASSET_URL}. Check your network and that release ${TAG} has a ${ASSET} asset."

# Basic sanity: non-empty file.
[ -s "$TMP_FILE" ] || fail "Downloaded file is empty."

# Atomic move into place; keep existing binary if anything fails.
mv -f "$TMP_FILE" "$BIN_PATH"
chmod +x "$BIN_PATH"
ok "Installed binary: ${BIN_PATH}"

# ---------------------------------------------------------------
# 5. Register PATH: ~/.mux-nf/bin on PATH (persist + current session hint)
# ---------------------------------------------------------------
PATH_LINE='export PATH="${HOME}/.mux-nf/bin:${PATH}"'
# If a custom install dir was chosen, point PATH at it instead.
if [ "$INSTALL_DIR" != "${HOME}/.mux-nf/bin" ]; then
  PATH_LINE="export PATH=\"${INSTALL_DIR}:\${PATH}\""
fi

add_to_rc() {
  local rc="$1"
  [ -f "$rc" ] || touch "$rc" 2>/dev/null || return 0
  if ! grep -qF '.mux-nf/bin' "$rc" 2>/dev/null && ! grep -qF "$INSTALL_DIR" "$rc" 2>/dev/null; then
    printf '\n# Mux-NF\n%s\n' "$PATH_LINE" >> "$rc"
    ok "Added PATH entry to ${rc}"
  fi
}

# Persist for common shells.
for rc in "${HOME}/.bashrc" "${HOME}/.zshrc" "${HOME}/.profile"; do
  add_to_rc "$rc"
done

# Termux also supports a system-wide profile.d directory.
if [ "$IS_TERMUX" = true ] && [ -n "${PREFIX:-}" ] && [ -d "${PREFIX}/etc/profile.d" ]; then
  TERMUX_PROFILE="${PREFIX}/etc/profile.d/mux-nf.sh"
  printf '%s\n' "$PATH_LINE" > "$TERMUX_PROFILE" 2>/dev/null || true
fi

# Make it available in THIS session immediately.
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) : ;;
  *) export PATH="${INSTALL_DIR}:${PATH}" ;;
esac
# Forget cached command lookups so `mux-nf` resolves to V2 first (e.g. V1 npm-linked).
hash -r 2>/dev/null || true

printf '%b\n' "${GREEN}=======================================${NC}"
ok "Installation complete!"
printf '%b\n' "Binary installed at: ${BLUE}${BIN_PATH}${NC}"
printf '%b\n' "Run it with:         ${YELLOW}${BIN_NAME}${NC}"
printf '\n'
warn "If 'mux-nf' is not found, restart your shell or run: ${PATH_LINE}"
