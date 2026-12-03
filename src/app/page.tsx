"use client";

import { useState } from 'react';
import { ShieldCheck, Bolt, Palette, Save } from 'reicon-react';
import { buttonVariants } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { LangToggle } from '@/components/lang-toggle';
import { CopyButton } from '@/components/copy-button';
import { dict, type Lang } from '@/lib/i18n';
import { INSTALL_CMD, GITHUB_URL, GITHUB_AUTHOR_URL, VERSION } from '@/lib/site';

const FEATURE_META = [
  { Icon: ShieldCheck, color: '#7aa2f7' },
  { Icon: Bolt, color: '#e0af68' },
  { Icon: Palette, color: '#bb9af7' },
  { Icon: Save, color: '#9ece6a' },
];

export default function Home() {
  const [lang, setLang] = useState<Lang>('en');
  const t = dict[lang];

  const features = [
    { title: t.feat1, desc: t.feat1Desc },
    { title: t.feat2, desc: t.feat2Desc },
    { title: t.feat3, desc: t.feat3Desc },
    { title: t.feat4, desc: t.feat4Desc },
  ];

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
            <li><LangToggle lang={lang} onChange={setLang} /></li>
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
                <div className="mx-auto text-[10px] sm:text-xs font-mono text-[#565f89]"><span className="nf" aria-hidden="true">{'\uF17B'}</span> user@termux:~</div>
              </div>
              {/* Terminal Window Body */}
              <div className="p-4 sm:p-5 font-mono text-[11px] sm:text-sm leading-relaxed overflow-x-auto">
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
            {features.map((f, i) => {
              const { Icon, color } = FEATURE_META[i];
              return (
                <Card key={f.title} className="bg-white/5 border-white/5 p-6 sm:p-8 hover:bg-white/10 hover:-translate-y-1 sm:hover:-translate-y-2 transition-[transform,background-color] duration-300 backdrop-blur-sm group">
                  <div className="mb-4 sm:mb-6 transform group-hover:scale-110 transition-transform"><Icon size={32} aria-hidden="true" color={color} className="sm:w-10 sm:h-10" /></div>
                  <h3 className="text-lg sm:text-xl font-bold mb-2 sm:mb-3 text-white">{f.title}</h3>
                  <p className="text-sm sm:text-base text-muted-foreground leading-relaxed">{f.desc}</p>
                </Card>
              );
            })}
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
              <CopyButton command={INSTALL_CMD} label={t.copy} />
            </div>
            <p className="text-center text-xs sm:text-sm text-[#565f89] mt-5 sm:mt-6 font-medium">{t.instNote}</p>
          </Card>
        </section>

      </main>

      <footer className="border-t border-white/5 py-8 sm:py-10 mt-6 sm:mt-10 text-center text-[#565f89] text-xs sm:text-sm">
        <p className="mb-2">
          {t.footerA} <a href="https://go.dev/" target="_blank" rel="noreferrer" className="text-[#7dcfff] hover:text-[#7aa2f7] hover:underline transition-colors font-semibold">Go</a> + <a href="https://charm.sh/" target="_blank" rel="noreferrer" className="text-[#bb9af7] hover:text-[#7dcfff] hover:underline transition-colors font-semibold">Charmbracelet</a>{t.footerB}<a href={GITHUB_AUTHOR_URL} target="_blank" rel="noreferrer" className="text-white hover:text-[#7aa2f7] hover:underline transition-colors font-bold">Razael</a>.
        </p>
        <p>{t.footerC}</p>
      </footer>
    </div>
  );
}
