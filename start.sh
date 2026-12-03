#!/usr/bin/env bash

# Bootstrap script to build and run Mux-NF (Go Edition)

set -e

detect_pkg_manager() {
  if [[ -d "/data/data/com.termux" ]] || [[ "${PREFIX:-}" == *"com.termux"* ]]; then
    if command -v pacman &> /dev/null; then
      PKG_MANAGER="pacman"
    else
      PKG_MANAGER="pkg"
    fi
  elif [[ "$(uname)" == "Darwin" ]]; then
    PKG_MANAGER="brew"
  elif [[ "$(uname)" == "Linux" ]]; then
    if command -v apt &> /dev/null; then
      PKG_MANAGER="apt"
    elif command -v pacman &> /dev/null; then
      PKG_MANAGER="pacman-linux"
    elif command -v dnf &> /dev/null; then
      PKG_MANAGER="dnf"
    else
      PKG_MANAGER="none"
    fi
  else
    PKG_MANAGER="none"
  fi
}

detect_pkg_manager

if ! command -v go &> /dev/null; then
  echo "Go is required to build Mux-NF."
  case "$PKG_MANAGER" in
    pacman)
      echo "Installing Go via Termux pacman..."
      pacman -Sy --noconfirm --needed golang
      ;;
    pkg)
      echo "Installing Go via Termux pkg..."
      pkg install -y golang
      ;;
    brew)
      echo "Please install Go via Homebrew: brew install go"
      exit 1
      ;;
    apt)
      echo "Please install Go: sudo apt install -y golang"
      exit 1
      ;;
    pacman-linux)
      echo "Please install Go: sudo pacman -S go"
      exit 1
      ;;
    *)
      echo "Please install Go using your package manager."
      exit 1
      ;;
  esac
fi

if [[ ! -x "./mux-nf" ]]; then
  echo "Building mux-nf binary..."
  CGO_ENABLED=1 go build -ldflags="-s -w" -o ./mux-nf .
fi

exec ./mux-nf "$@"
