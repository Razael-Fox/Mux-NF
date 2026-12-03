"use client";

import React, { useState } from 'react';
import { ShieldCheck, Bolt, Palette, Save, Copy, Globe } from 'reicon-react';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

const INSTALL_CMD = 'curl -fsSL https://mux-nf.razael-fox.my.id/install | bash';
const GITHUB_URL = 'https://github.com/Razael-Fox/Mux-NF';
const VERSION = '2.0.0';

const dict = {
  en: {
    navFeat: "Features",
    navInst: "Installation",
    heroTitleA: "Level up your ",
    heroTitleB: "Terminal",
    heroTitleC: " Experience.",
    heroSub: "Blazing-fast interactive CLI Nerd Font manager for Termux, macOS, and Linux. Single native binary, written in Go with the Charmbracelet TUI ecosystem. Tokyo Night aesthetic.",
    btnInstall: "Start Installation",
    btnFeat: "Explore Features",
    termVer: "Version",
    termStatus: "Modern • Animated • Interactive",
    termMenu: "Main Menu:",
    termOpt1: "❯ Install New Fonts",
    termOpt2: "  Switch Active Font",
    termOpt3: "  View Logs",
    termOpt4: "  Backup Profile",
    termOpt5: "  Restore Profile",
    termOpt6: "  Clear Cache",
    termOpt7: "  Exit",
    featTitleA: "Core ",
    featTitleB: "Advantages",
    featSub: "A memory-safe, single-binary Go app designed to run lightning-fast without sacrificing stability on mobile OS.",
    feat1: "Anti-OOM",
    feat1Desc: "Memory-safe streaming: archives download to a .part file, then extract only .ttf/.otf via archive/zip. Never fully loaded into RAM.",
    feat2: "Async Extraction",
    feat2Desc: "Extracts hundreds of massive zip files in the background without freezing TUI animations, with live progress.",
    feat3: "Premium UI",
    feat3Desc: "Tokyo Night + Bubbletea alternate-screen TUI, searchable multi-select, dynamic navigation, smooth animated progress.",
    feat4: "Smart Caching",
    feat4Desc: "Switch fonts anytime instantly from local cache, offline fallback to cached archives, no internet quota wasted.",
    instTitleA: "One Command, ",
    instTitleB: "Thousands of Fonts",
    instSub: "No manual installation needed. Just run this command in your Termux, macOS, or Linux terminal.",
    instNote: "✨ Auto-detects your platform, downloads a prebuilt binary, adds it to your PATH. No Node.js runtime, no Go, no git needed.",
    copy: "Copy",
    footerA: "Built with ",
    footerB: " by ",
    footerC: "Mux-NF © 2026. MIT licensed."
  },
  id: {
    navFeat: "Fitur",
    navInst: "Instalasi",
    heroTitleA: "Tingkatkan Pengalaman ",
    heroTitleB: "Terminal",
    heroTitleC: " Anda.",
    heroSub: "Manajer Nerd Font CLI interaktif super cepat untuk Termux, macOS, dan Linux. Single binary native, ditulis dalam Go dengan ekosistem TUI Charmbracelet. Aesthetic Tokyo Night.",
    btnInstall: "Mulai Instalasi",
    btnFeat: "Jelajahi Fitur",
    termVer: "Versi",
    termStatus: "Modern • Animated • Interactive",
    termMenu: "Menu Utama:",
    termOpt1: "❯ Instal Font Baru",
    termOpt2: "  Ganti Font Aktif",
    termOpt3: "  Lihat Log",
    termOpt4: "  Backup Profil",
    termOpt5: "  Pulihkan Profil",
    termOpt6: "  Bersihkan Cache",
    termOpt7: "  Keluar",
    featTitleA: "Keunggulan ",
    featTitleB: "Utama",
    featSub: "Aplikasi Go single-binary memory-safe yang dirancang secepat kilat tanpa mengorbankan stabilitas di OS seluler.",
    feat1: "Anti-OOM",
    feat1Desc: "Streaming memory-safe: arsip diunduh ke file .part, lalu ekstrak hanya .ttf/.otf via archive/zip. Tidak pernah dimuat penuh ke RAM.",
    feat2: "Ekstraksi Async",
    feat2Desc: "Mengekstrak ratusan file zip raksasa di background tanpa membekukan animasi TUI, dengan progress langsung.",
    feat3: "Premium UI",
    feat3Desc: "TUI alternate-screen Tokyo Night + Bubbletea, multi-select searchable, navigasi dinamis, progress animasi halus.",
    feat4: "Smart Caching",
    feat4Desc: "Ganti font kapan saja secara instan dari cache lokal, fallback offline ke arsip cache, tidak membuang kuota internet.",
    instTitleA: "Satu Perintah, ",
    instTitleB: "Ribuan Font",
    instSub: "Tidak perlu instalasi manual. Cukup jalankan perintah ini di terminal Termux, macOS, atau Linux kamu.",
    instNote: "✨ Deteksi platform otomatis, unduh binary prebuilt, tambahkan ke PATH. Tidak perlu runtime Node.js, Go, atau git.",
    copy: "Salin",
    footerA: "Dibuat dengan ",
    footerB: " oleh ",
    footerC: "Mux-NF © 2026. Lisensi MIT."
  }
};

export default function Home() {
  const [lang, setLang] = useState<'en' | 'id'>('en');
  const t = dict[lang];

  return (
    <div className="min-h-screen bg-background text-foreground font-sans selection:bg-primary selection:text-primary-foreground relative overflow-x-hidden">
      {/* Skip link */}
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-[100] focus:top-2 focus:left-2 focus:bg-background focus:text-foreground focus:border focus:border-ring focus:rounded-md focus:p-2">
        Skip to content
      </a>
      {/* Decorative Glows */}
      <div className="absolute top-0 left-1/4 w-72 h-72 sm:w-96 sm:h-96 bg-[#7aa2f7] rounded-full mix-blend-screen filter blur-[100px] sm:blur-[128px] opacity-20 animate-pulse"></div>
      <div className="absolute bottom-0 right-1/4 w-72 h-72 sm:w-96 sm:h-96 bg-[#bb9af7] rounded-full mix-blend-screen filter blur-[100px] sm:blur-[128px] opacity-20 animate-pulse" style={{ animationDelay: '2s' }}></div>

      {/* Navbar */}
      <nav className="fixed w-full z-50 bg-background/70 backdrop-blur-lg border-b border-white/5">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-3 sm:py-4 flex justify-between items-center">
          <div className="text-lg sm:text-xl font-bold tracking-tight text-white">
            Mux-NF<span className="text-[#bb9af7]">.</span>
          </div>
          <ul className="flex space-x-3 sm:space-x-6 lg:space-x-8 items-center text-xs sm:text-sm font-medium">
            <li className="hidden md:block"><a href="#features" className="hover:text-[#7aa2f7] transition-colors">{t.navFeat}</a></li>
            <li className="hidden md:block"><a href="#installation" className="hover:text-[#7aa2f7] transition-colors">{t.navInst}</a></li>
            <li>
              <Button
                variant="ghost"
                onClick={() => setLang(lang === 'en' ? 'id' : 'en')}
                className="flex items-center gap-1.5 h-11 px-3"
                title="Toggle Language"
              >
                <Globe size={16} aria-hidden="true" />
                <span className="uppercase font-bold">{lang}</span>
              </Button>
            </li>
            <li>
              <a href={GITHUB_URL} target="_blank" rel="noreferrer" className={buttonVariants({ variant: "outline", className: "font-bold h-11 px-4" })}>
                GitHub
              </a>
            </li>
          </ul>
        </div>
      </nav>

      <main id="main" className="relative z-10 pt-24 sm:pt-32 pb-16 sm:pb-20">
        {/* Hero Section */}
        <section className="max-w-6xl mx-auto px-4 sm:px-6 grid lg:grid-cols-2 gap-10 sm:gap-16 items-center min-h-[75vh]">
          <div className="space-y-6 sm:space-y-8 text-center lg:text-left">
            <h1 className="text-4xl sm:text-5xl lg:text-6xl xl:text-7xl font-extrabold tracking-tight leading-tight text-white">
              {t.heroTitleA} <br className="hidden sm:block"/>
              <span className="text-transparent bg-clip-text bg-gradient-to-r from-[#7aa2f7] to-[#bb9af7]">{t.heroTitleB}</span>{t.heroTitleC}
            </h1>
            <p className="text-base sm:text-lg text-muted-foreground leading-relaxed max-w-lg mx-auto lg:mx-0">
              {t.heroSub}
            </p>
            <div className="flex flex-col sm:flex-row flex-wrap gap-4 pt-2 sm:pt-4 justify-center lg:justify-start">
              <a href="#installation" className={buttonVariants({ className: "font-bold h-11 px-6 sm:px-8 shadow-[0_0_20px_rgba(122,162,247,0.3)]" })}>
                {t.btnInstall}
              </a>
              <a href="#features" className={buttonVariants({ variant: "secondary", className: "font-medium h-11 px-6" })}>
                {t.btnFeat}
              </a>
            </div>
          </div>

          {/* Terminal Mockup */}
          <div className="relative group w-full max-w-full sm:max-w-lg mx-auto mt-8 lg:mt-0 lg:ml-auto">
            <div className="absolute -inset-1 bg-gradient-to-r from-[#7aa2f7] to-[#bb9af7] rounded-xl blur opacity-25 group-hover:opacity-40 transition duration-1000"></div>
            <div className="relative bg-card border border-white/10 rounded-xl overflow-hidden shadow-2xl">
              {/* Terminal Window Header */}
              <div className="flex items-center px-3 sm:px-4 py-2 sm:py-3 bg-background border-b border-white/5">
                <div className="flex space-x-1.5 sm:space-x-2">
                  <div className="w-2.5 h-2.5 sm:w-3 sm:h-3 rounded-full bg-[#f7768e]"></div>
                  <div className="w-2.5 h-2.5 sm:w-3 sm:h-3 rounded-full bg-[#e0af68]"></div>
                  <div className="w-2.5 h-2.5 sm:w-3 sm:h-3 rounded-full bg-[#9ece6a]"></div>
                </div>
                <div className="mx-auto text-[10px] sm:text-xs font-mono text-[#565f89]">user@termux:~</div>
              </div>
              {/* Terminal Window Body */}
              <div className="p-4 sm:p-5 font-mono text-[11px] sm:text-sm leading-relaxed overflow-x-auto scrollbar-hide">
                <p><span className="text-[#9ece6a]">user@termux</span> <span className="text-[#7aa2f7]">~</span> $ mux-nf</p>
                <div className="mt-3 sm:mt-4">
                  <pre className="text-[#7dcfff] font-bold leading-tight text-[8px] sm:text-xs md:text-sm">
{`   __  __ _   ___  __   _  _ ___ 
  |  \\/  | | | \\ \\/ /  | \\| | __|
  | |\\/| | |_| |>  <   | .\\\` | _| 
  |_|  |_|\\__,_/_/\\_\\  |_|\\_|_|  `}
                  </pre>
                  <div className="mt-3 sm:mt-4 flex flex-col sm:flex-row sm:justify-between sm:items-center">
                    <span className="text-[#7aa2f7] font-bold">Mux-NF Manager</span>
                    <span className="mt-1 sm:mt-0"><span className="text-[#565f89]">{t.termVer}</span> <span className="text-[#9ece6a] font-bold">{VERSION} Stable</span></span>
                  </div>
                  <p className="text-[#e0af68] mt-1 mb-3 sm:mb-4">{t.termStatus}</p>

                  <p className="text-[#bb9af7] font-bold">{t.termMenu}</p>
                  <p className="text-[#7dcfff] font-bold">{t.termOpt1}</p>
                  <p className="text-foreground">{t.termOpt2}</p>
                  <p className="text-foreground">{t.termOpt3}</p>
                  <p className="text-foreground">{t.termOpt4}</p>
                  <p className="text-foreground">{t.termOpt5}</p>
                  <p className="text-foreground">{t.termOpt6}</p>
                  <p className="text-foreground">{t.termOpt7}</p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Features Section */}
        <section id="features" className="scroll-mt-24 max-w-6xl mx-auto px-4 sm:px-6 py-20 sm:py-24 lg:py-32">
          <div className="text-center mb-12 sm:mb-16 space-y-3 sm:space-y-4">
            <h2 className="text-3xl sm:text-4xl lg:text-5xl font-bold text-white">{t.featTitleA}<span className="text-transparent bg-clip-text bg-gradient-to-r from-[#bb9af7] to-[#7dcfff]">{t.featTitleB}</span></h2>
            <p className="text-muted-foreground max-w-2xl mx-auto text-base sm:text-lg">{t.featSub}</p>
          </div>

          <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
            {[
              { icon: <ShieldCheck size={32} aria-hidden="true" className="text-[#7aa2f7] sm:w-10 sm:h-10" />, title: t.feat1, desc: t.feat1Desc },
              { icon: <Bolt size={32} aria-hidden="true" className="text-[#e0af68] sm:w-10 sm:h-10" />, title: t.feat2, desc: t.feat2Desc },
              { icon: <Palette size={32} aria-hidden="true" className="text-[#bb9af7] sm:w-10 sm:h-10" />, title: t.feat3, desc: t.feat3Desc },
              { icon: <Save size={32} aria-hidden="true" className="text-[#9ece6a] sm:w-10 sm:h-10" />, title: t.feat4, desc: t.feat4Desc }
            ].map((f, i) => (
              <Card key={i} className="bg-white/5 border-white/5 p-6 sm:p-8 hover:bg-white/10 hover:-translate-y-1 sm:hover:-translate-y-2 transition-[transform,background-color] duration-300 backdrop-blur-sm group">
                <div className="mb-4 sm:mb-6 transform group-hover:scale-110 transition-transform">{f.icon}</div>
                <h3 className="text-lg sm:text-xl font-bold mb-2 sm:mb-3 text-white">{f.title}</h3>
                <p className="text-sm sm:text-base text-muted-foreground leading-relaxed">{f.desc}</p>
              </Card>
            ))}
          </div>
        </section>

        {/* Installation Section */}
        <section id="installation" className="scroll-mt-24 max-w-4xl mx-auto px-4 sm:px-6 py-10 sm:py-12">
          <Card className="bg-gradient-to-br from-background to-card border-white/10 p-6 sm:p-8 lg:p-12 rounded-2xl sm:rounded-3xl shadow-2xl relative overflow-hidden">
            <div className="absolute top-0 right-0 w-48 h-48 sm:w-64 sm:h-64 bg-[#7dcfff] rounded-full mix-blend-screen filter blur-[100px] sm:blur-[120px] opacity-10"></div>

            <div className="text-center">
              <h2 className="text-2xl sm:text-3xl lg:text-4xl font-bold mb-4 sm:mb-6 text-white">{t.instTitleA}<span className="text-[#7dcfff]">{t.instTitleB}</span></h2>
              <p className="text-sm sm:text-base text-muted-foreground mb-8 sm:mb-10 lg:text-lg">{t.instSub}</p>
            </div>

            <div className="flex flex-col sm:flex-row items-center justify-between bg-black/50 border border-white/10 rounded-xl p-3 sm:p-4 max-w-2xl mx-auto font-mono text-xs sm:text-sm shadow-inner group">
              <code translate="no" className="text-[#9ece6a] break-all sm:break-normal text-left flex-1 mb-3 sm:mb-0 w-full">
                <span className="text-[#565f89] select-none mr-2 sm:mr-3">$</span>
                {INSTALL_CMD}
              </code>
              <Button
                variant="secondary"
                onClick={() => navigator.clipboard.writeText(INSTALL_CMD)}
                className="w-full sm:w-auto font-sans shrink-0 h-11"
              >
                <Copy size={16} aria-hidden="true" /> {t.copy}
              </Button>
            </div>
            <p className="text-center text-xs sm:text-sm text-[#565f89] mt-5 sm:mt-6 font-medium">{t.instNote}</p>
          </Card>
        </section>

      </main>

      <footer className="border-t border-white/5 py-8 sm:py-10 mt-6 sm:mt-10 text-center text-[#565f89] text-xs sm:text-sm">
        <p className="mb-2">
          {t.footerA} <a href="https://go.dev/" target="_blank" rel="noreferrer" className="text-[#7dcfff] hover:text-[#7aa2f7] hover:underline transition-colors font-semibold">Go</a> + <a href="https://charm.sh/" target="_blank" rel="noreferrer" className="text-[#bb9af7] hover:text-[#7dcfff] hover:underline transition-colors font-semibold">Charmbracelet</a>{t.footerB}<a href="https://github.com/Razael-Fox" target="_blank" rel="noreferrer" className="text-white hover:text-[#7aa2f7] hover:underline transition-colors font-bold">Razael</a>.
        </p>
        <p>{t.footerC}</p>
      </footer>
    </div>
  );
}
