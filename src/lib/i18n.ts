export type Lang = 'en' | 'id';

const en = {
  navFeat: 'Features',
  navInst: 'Installation',
  heroTitleA: 'Mux-NF: Level up your ',
  heroTitleB: 'Terminal',
  heroTitleC: ' Experience.',
  heroSub:
    'Interactive CLI Nerd Font manager for Termux, macOS, and Linux. One native Go binary.',
  btnInstall: 'Start Installation',
  btnFeat: 'Explore Features',
  featTitleA: 'Core ',
  featTitleB: 'Advantages',
  featSub: 'Single-binary Go app. Memory-safe on mobile.',
  feat1: 'Anti-OOM',
  feat1Desc:
    'Memory-safe streaming: archives download to a .part file, then extract only .ttf/.otf via archive/zip. Never fully loaded into RAM.',
  feat2: 'Async Extraction',
  feat2Desc:
    'Extracts hundreds of massive zip files in the background without freezing TUI animations, with live progress.',
  feat3: 'Premium UI',
  feat3Desc:
    'Tokyo Night + Bubbletea alternate-screen TUI, searchable multi-select, dynamic navigation, smooth animated progress.',
  feat4: 'Smart Caching',
  feat4Desc:
    'Switch fonts anytime instantly from local cache, offline fallback to cached archives, no internet quota wasted.',
  instTitleA: 'One Command, ',
  instTitleB: 'Thousands of Fonts',
  instSub:
    'No manual installation needed. Just run this command in your Termux, macOS, or Linux terminal.',
  instNote: 'No Node.js, no Go, no git. Prebuilt binary.',
  copy: 'Copy',
  copied: 'Copied',
  copyFailed: 'Copy failed. Select the command and copy it manually.',
  copyFailedShort: 'Failed',
  footerA: 'Built with ',
  footerB: ' by ',
  footerC: 'Mux-NF © 2026. MIT licensed.',
  notFoundTitle: 'Page not found',
  notFoundDesc:
    'The page you are looking for does not exist or has moved. Check the URL, or start from one of these:',
  notFoundHome: 'Back to home',
  notFoundDocs: 'Read the docs',
};

const id: typeof en = {
  navFeat: 'Fitur',
  navInst: 'Instalasi',
  heroTitleA: 'Mux-NF: Tingkatkan Pengalaman ',
  heroTitleB: 'Terminal',
  heroTitleC: ' Anda.',
  heroSub:
    'Manajer Nerd Font CLI interaktif untuk Termux, macOS, dan Linux. Satu binary native Go.',
  btnInstall: 'Mulai Instalasi',
  btnFeat: 'Jelajahi Fitur',
  featTitleA: 'Keunggulan ',
  featTitleB: 'Utama',
  featSub: 'Aplikasi Go single-binary. Memory-safe di mobile.',
  feat1: 'Anti-OOM',
  feat1Desc:
    'Streaming memory-safe: arsip diunduh ke file .part, lalu ekstrak hanya .ttf/.otf via archive/zip. Tidak pernah dimuat penuh ke RAM.',
  feat2: 'Ekstraksi Async',
  feat2Desc:
    'Mengekstrak ratusan file zip raksasa di background tanpa membekukan animasi TUI, dengan progress langsung.',
  feat3: 'Premium UI',
  feat3Desc:
    'TUI alternate-screen Tokyo Night + Bubbletea, multi-select searchable, navigasi dinamis, progress animasi halus.',
  feat4: 'Smart Caching',
  feat4Desc:
    'Ganti font kapan saja secara instan dari cache lokal, fallback offline ke arsip cache, tidak membuang kuota internet.',
  instTitleA: 'Satu Perintah, ',
  instTitleB: 'Ribuan Font',
  instSub:
    'Tidak perlu instalasi manual. Cukup jalankan perintah ini di terminal Termux, macOS, atau Linux kamu.',
  instNote: 'Tanpa Node.js, Go, atau git. Binary prebuilt.',
  copy: 'Salin',
  copied: 'Tersalin',
  copyFailed: 'Gagal menyalin. Pilih perintahnya lalu salin manual.',
  copyFailedShort: 'Gagal',
  footerA: 'Dibuat dengan ',
  footerB: ' oleh ',
  footerC: 'Mux-NF © 2026. Lisensi MIT.',
  notFoundTitle: 'Halaman tidak ditemukan',
  notFoundDesc:
    'Halaman yang kamu cari tidak ada atau sudah dipindahkan. Cek URL-nya, atau mulai dari salah satu ini:',
  notFoundHome: 'Kembali ke beranda',
  notFoundDocs: 'Baca dokumentasi',
};

export type Dict = typeof en;
export const dict: Record<Lang, Dict> = { en, id };
