## 🔄 Proposal: Rewrite Mux-NF dari TypeScript/Node.js ke Go

**Type:** `enhancement` `refactor` `performance`

---

## 📋 Latar Belakang

Mux-NF saat ini ditulis menggunakan **TypeScript + React Ink** dan berjalan di atas Node.js runtime. Setelah analisis mendalam terhadap codebase, ditemukan sejumlah bottleneck performa yang bersifat struktural — artinya tidak bisa diselesaikan hanya dengan patch kecil, melainkan berakar pada pilihan runtime itu sendiri.

Proposal ini mengusulkan penulisan ulang penuh ke **Go**, menggunakan ekosistem TUI **Charmbracelet** (Bubbletea + Bubbles + Lipgloss).

---

## 🐛 Masalah yang Ada Sekarang

- **Startup lambat** (~300–400ms) hanya karena booting Node.js runtime
- **RAM boros** (~60MB+ idle) karena V8 engine dan React reconciler
- **`node_modules`** berukuran ratusan MB — masalah nyata di Termux
- **Blocking I/O** di beberapa fungsi kritis (`findFilesRecursively`, logger, configurator)
- **Workaround cooling period** 3 detik antar-install font sebagai pengganti memory management yang proper
- **DNS check ganda** sebelum fetch menambah latency 100–500ms di jaringan lambat
- Tidak ada single binary — pengguna harus install Node.js + npm terlebih dahulu

---

## ✅ Target Setelah Rewrite

| Metrik | Sekarang (Node.js) | Target (Go) |
|---|---|---|
| Startup time | ~350ms | <10ms |
| RAM idle | ~65MB | ~10MB |
| Ukuran distribusi | ~150MB (dengan node_modules) | ~6MB (single binary) |
| Dependency runtime | Node.js v18+ | Tidak ada |
| Install di Termux | `npm install -g` | Satu file binary |

---

## 🛠️ Stack Teknis Go

| Kebutuhan | Library |
|---|---|
| TUI Framework | [`bubbletea`](https://github.com/charmbracelet/bubbletea) |
| Komponen UI siap pakai | [`bubbles`](https://github.com/charmbracelet/bubbles) |
| Styling & warna | [`lipgloss`](https://github.com/charmbracelet/lipgloss) |
| HTTP Client | `net/http` (stdlib) |
| ZIP Extraction | `archive/zip` (stdlib) |
| Cross-compile | `GOOS=linux GOARCH=arm64 go build` |

---

## 🎨 TUI Design

### Struktur Layar

Semua screen berjalan di **alternate screen buffer** (`\x1b[?1049h`) — sama seperti implementasi saat ini, sehingga terminal pengguna tidak terkotori output.

---

### Screen 1 — Header (Global, selalu tampil)

```
╭──────────────────────────────────────────────────╮
│  󰊧  Mux-NF  v2.0.0          Termux │ online   │
╰──────────────────────────────────────────────────╯
```

- Icon Nerd Font di judul (sama seperti sekarang)
- Badge platform dan status koneksi internet di kanan
- Warna: Tokyo Night theme (`#7aa2f7` primary, `#bb9af7` secondary)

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

- Navigasi dengan arrow key
- Cursor `❯` berwarna accent
- Item yang dipilih di-highlight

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

- Real-time filter saat mengetik
- Multi-select dengan toggle `○` / `●`
- Item cached ditandai warna hijau + ` ✓`
- Scroll virtual untuk daftar panjang

---

### Screen 4 — Processing / Download

```
  Installing Fonts  (2 / 5)

  Font      :  FiraCode.zip
  Status    :  Downloading...

  ████████████████░░░░░░░░░░░░░░  54%

  ✓  NerdFontsSymbolsOnly.zip
  ✓  Hack.zip
  …  FiraCode.zip              ← sedang diproses
  -  JetBrainsMono.zip
  -  Meslo.zip
```

- Progress bar karakter unicode (`█` / `░`)
- Daftar queue font dengan status per-item
- Status: `✓` selesai, `✗` gagal, `…` sedang proses, `-` menunggu

---

### Screen 5 — Spinner (Loading)

```
  ⠸  Fetching font list from GitHub...
```

- Spinner animasi Braille `⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏`
- Tersedia via `bubbles/spinner`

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
- Timestamp per baris
- Warna merah untuk error, hijau untuk sukses

---

## 📁 Struktur Direktori Go (Rencana)

```
Mux-NF/
├── main.go
├── go.mod
├── go.sum
├── internal/
│   ├── tui/
│   │   ├── app.go          # Root Bubbletea model
│   │   ├── menu.go         # Main menu screen
│   │   ├── fontlist.go     # Searchable font list
│   │   ├── progress.go     # Download progress screen
│   │   ├── logviewer.go    # Log viewer screen
│   │   └── styles.go       # Lipgloss Tokyo Night theme
│   ├── github/
│   │   └── client.go       # Fetch font list dari GitHub API
│   ├── downloader/
│   │   └── download.go     # Stream download + progress
│   ├── installer/
│   │   └── install.go      # ZIP extract + font copy
│   └── platform/
│       └── detect.go       # Deteksi Termux / macOS / Linux
├── AGENTS.md
├── GEMINI.md
└── README.md
```

---

## 🗺️ Rencana Pengerjaan

- [ ] Setup project Go (`go mod init`, struktur direktori)
- [ ] Port `platform/detect.go` — deteksi Termux/macOS/Linux
- [ ] Port `github/client.go` — fetch font list, offline fallback
- [ ] Port `downloader/download.go` — streaming download dengan progress callback
- [ ] Port `installer/install.go` — extract ZIP + copy font file
- [ ] Implementasi TUI: `styles.go` (Tokyo Night theme via Lipgloss)
- [ ] Implementasi TUI: `menu.go` (main menu dengan navigasi)
- [ ] Implementasi TUI: `fontlist.go` (searchable + multi-select list)
- [ ] Implementasi TUI: `progress.go` (download/install progress screen)
- [ ] Implementasi TUI: `logviewer.go` (scrollable log viewer)
- [ ] Implementasi TUI: `app.go` (root model, screen routing)
- [ ] CLI args (non-interactive mode: `mux-nf --install FiraCode`)
- [ ] Cross-compile untuk `linux/arm64` (Termux), `linux/amd64`, `darwin/arm64`
- [ ] Update `install.sh` untuk distribusi binary baru
- [ ] Update `README.md`

---

## 🔗 Referensi

- [Bubbletea — GitHub](https://github.com/charmbracelet/bubbletea)
- [Bubbles — Komponen TUI siap pakai](https://github.com/charmbracelet/bubbles)
- [Lipgloss — Styling terminal](https://github.com/charmbracelet/lipgloss)
- [Tokyo Night Theme Colors](https://github.com/folke/tokyonight.nvim)
- [Nerd Fonts GitHub Releases API](https://api.github.com/repos/ryanoasis/nerd-fonts/releases/latest)
