#!/usr/bin/env bash

# =======================================================
# Mux-NF Manager - Installer Script (Go Edition)
# Host this file at: https://mux-nf.razael-fox.my.id/install
# =======================================================

set -e

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}=======================================${NC}"
echo -e "${GREEN}   Mux-NF Manager Installer (Go)${NC}"
echo -e "${BLUE}=======================================${NC}"

# 1. Detect environment (Termux vs Linux/macOS)
if [ -d "/data/data/com.termux" ] || [[ "${PREFIX:-}" == *"com.termux"* ]]; then
  IS_TERMUX=true
  echo -e "${YELLOW}[*] Lingkungan Termux terdeteksi.${NC}"
else
  IS_TERMUX=false
  echo -e "${YELLOW}[*] Lingkungan Linux/macOS terdeteksi.${NC}"
fi

install_termux_pkg() {
  local pkgs=("$@")
  if command -v pacman &> /dev/null; then
    pacman -Sy --noconfirm --needed "${pkgs[@]}"
  elif command -v pkg &> /dev/null; then
    pkg update -y && pkg install -y "${pkgs[@]}"
  else
    echo -e "${RED}[!] Gagal: Tidak menemukan pkg maupun pacman di Termux.${NC}"
    exit 1
  fi
}

# 2. Check required build dependencies (Go & Git)
echo -e "${BLUE}[*] Memeriksa dependensi sistem...${NC}"
if ! command -v go &> /dev/null; then
  echo -e "${YELLOW}[*] Go belum terinstal. Memasang Go...${NC}"
  if [ "$IS_TERMUX" = true ]; then
    install_termux_pkg golang
  else
    echo -e "${RED}[!] Gagal: Go tidak ditemukan. Harap instal Go (https://go.dev/dl/) terlebih dahulu.${NC}"
    exit 1
  fi
fi

if ! command -v git &> /dev/null; then
  echo -e "${YELLOW}[*] Git belum terinstal. Memasang Git...${NC}"
  if [ "$IS_TERMUX" = true ]; then
    install_termux_pkg git
  else
    echo -e "${RED}[!] Gagal: Git tidak ditemukan. Harap instal Git terlebih dahulu.${NC}"
    exit 1
  fi
fi

# 3. Clone or update repository
INSTALL_DIR="$HOME/.mux-nf/repo"
REPO_URL="https://github.com/Razael-Fox/Mux-NF.git"

mkdir -p "$HOME/.mux-nf"
echo -e "${BLUE}[*] Mengunduh Mux-NF Manager...${NC}"
if [ -d "$INSTALL_DIR/.git" ]; then
  echo -e "${YELLOW}[*] Menemukan instalasi lama. Memperbarui...${NC}"
  cd "$INSTALL_DIR"
  git pull origin main
else
  rm -rf "$INSTALL_DIR"
  git clone "$REPO_URL" "$INSTALL_DIR"
  cd "$INSTALL_DIR"
fi

# 4. Compile single binary
echo -e "${BLUE}[*] Mengkompilasi single binary Go...${NC}"
if [ "$IS_TERMUX" = true ]; then
  BIN_DIR="${PREFIX:-/data/data/com.termux/files/usr}/bin"
else
  if [ -w "/usr/local/bin" ]; then
    BIN_DIR="/usr/local/bin"
  else
    BIN_DIR="$HOME/.local/bin"
    mkdir -p "$BIN_DIR"
  fi
fi

CGO_ENABLED=1 go build -ldflags="-s -w" -o "$BIN_DIR/mux-nf" .
chmod +x "$BIN_DIR/mux-nf"

echo -e "${GREEN}=======================================${NC}"
echo -e "${GREEN}✔ Instalasi Berhasil Diselesaikan!${NC}"
echo -e "${GREEN}=======================================${NC}"
echo -e "Binary terpasang di: ${BLUE}$BIN_DIR/mux-nf${NC}"
echo -e "Jalankan kapan saja dengan mengetik: ${YELLOW}mux-nf${NC}"
