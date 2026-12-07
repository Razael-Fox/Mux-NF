"use client";

import { useEffect, useState } from 'react';
import Image from 'next/image';
import { ShieldCheck, Bolt, Palette, Save } from 'reicon-react';
import { buttonVariants } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { LangToggle } from '@/components/lang-toggle';
import { CopyButton } from '@/components/copy-button';
import { CliDemoContainer } from '@/components/cli-demo-container';
import { dict, type Lang } from '@/lib/i18n';
import { INSTALL_CMD, GITHUB_URL, GITHUB_AUTHOR_URL } from '@/lib/site';
import { REAL_INSTALL } from '@/lib/transcripts';

const FEATURE_META = [
  { Icon: ShieldCheck, tone: 'text-tn-blue' },
  { Icon: Bolt, tone: 'text-tn-yellow' },
  { Icon: Palette, tone: 'text-tn-purple' },
  { Icon: Save, tone: 'text-tn-green' },
];

export default function Home() {
  const [lang, setLang] = useState<Lang>('en');
  const [scrolled, setScrolled] = useState(false);
  const t = dict[lang];

  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 8);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  const features = [
    { title: t.feat1, desc: t.feat1Desc },
    { title: t.feat2, desc: t.feat2Desc },
    { title: t.feat3, desc: t.feat3Desc },
    { title: t.feat4, desc: t.feat4Desc },
  ];

  return (
    <div className="min-h-dvh bg-background text-foreground font-sans relative overflow-x-hidden">
      {/* Skip link */}
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-[100] focus:top-2 focus:left-2 focus:bg-background focus:text-foreground focus:border focus:border-ring focus:rounded-md focus:p-2">
        Skip to content
      </a>
      {/* Decorative Glows */}
      <div aria-hidden="true" className="pointer-events-none absolute top-0 left-1/4 w-72 h-72 sm:w-96 sm:h-96 bg-tn-blue rounded-full mix-blend-screen filter blur-[100px] sm:blur-[128px] opacity-20 motion-safe:animate-pulse"></div>
      <div aria-hidden="true" className="pointer-events-none absolute bottom-0 right-1/4 w-72 h-72 sm:w-96 sm:h-96 bg-tn-purple rounded-full mix-blend-screen filter blur-[100px] sm:blur-[128px] opacity-20 motion-safe:animate-pulse" style={{ animationDelay: '2s' }}></div>

      {/* Navbar: flat at rest, becomes a floating glass pill once scrolled */}
      <header className="fixed inset-x-0 top-0 z-50 px-4 pt-[env(safe-area-inset-top)] sm:px-6">
        <nav aria-label="Primary" className="relative mx-auto mt-3 max-w-6xl sm:mt-4">
          <div
            aria-hidden="true"
            className={`liquid-glass absolute inset-0 origin-top rounded-2xl transition-[opacity,transform] duration-300 ease-out ${scrolled ? 'scale-100 opacity-100' : 'scale-[0.98] opacity-0'}`}
          />
          <div className="relative flex justify-between items-center px-4 sm:px-6 py-2">
            <div className="text-lg sm:text-xl font-bold tracking-tight text-foreground">
              Mux-NF<span className="text-tn-purple">.</span>
            </div>
            <ul className="flex gap-3 sm:gap-6 lg:gap-8 items-center text-xs sm:text-sm font-medium">
              <li className="hidden md:block"><a href="#features" className="hover:text-tn-blue transition-colors">{t.navFeat}</a></li>
              <li className="hidden md:block"><a href="#installation" className="hover:text-tn-blue transition-colors">{t.navInst}</a></li>
              <li><LangToggle lang={lang} onChange={setLang} /></li>
              <li>
                <a href={GITHUB_URL} target="_blank" rel="noreferrer" className={buttonVariants({ variant: "outline", className: "font-bold h-11 px-4" })}>
                  GitHub
                </a>
              </li>
            </ul>
          </div>
        </nav>
      </header>

      <main id="main" className="relative z-10 pt-24 sm:pt-32 pb-16 sm:pb-20">
        {/* Hero Section */}
        <section className="max-w-4xl mx-auto px-4 sm:px-6 flex min-h-[70svh] flex-col items-center justify-center gap-6 sm:gap-8 text-center">
          <h1 className="text-4xl sm:text-5xl lg:text-6xl xl:text-7xl font-extrabold tracking-tight leading-[1.1] text-balance text-foreground">
            {t.heroTitleA} <br className="hidden sm:block"/>
            <span className="text-transparent bg-clip-text bg-gradient-to-r from-tn-blue to-tn-purple">{t.heroTitleB}</span>{t.heroTitleC}
          </h1>
          <p className="text-base sm:text-lg text-muted-foreground leading-relaxed text-pretty max-w-xl">
            {t.heroSub}
          </p>
          <div className="flex flex-col sm:flex-row flex-wrap gap-4 pt-2 justify-center">
            <a href="#installation" className={buttonVariants({ className: "font-bold h-11 px-6 sm:px-8 shadow-[0_0_20px_rgba(122,162,247,0.3)]" })}>
              {t.btnInstall}
            </a>
            <a href="#features" className={buttonVariants({ variant: "secondary", className: "font-medium h-11 px-6" })}>
              {t.btnFeat}
            </a>
          </div>
        </section>

        <section className="max-w-6xl mx-auto px-4 sm:px-6 py-10 sm:py-12">
          <h2 className="sr-only">Screenshots</h2>
          <CliDemoContainer>
            <div className="grid items-center gap-4 sm:grid-cols-2">
              <Image
                src="/assets/mainmenu-ss.png"
                alt="Mux-NF main menu on Termux"
                width={720}
                height={512}
                sizes="(min-width: 640px) 50vw, 100vw"
                className="mx-auto h-auto w-full max-w-md rounded-md border border-white/10 bg-background object-contain"
                loading="lazy"
              />
              <Image
                src="/assets/installmenu-ss.png"
                alt="Mux-NF install new fonts menu on Termux"
                width={624}
                height={720}
                sizes="(min-width: 640px) 50vw, 100vw"
                className="mx-auto h-auto w-full max-w-md rounded-md border border-white/10 bg-background object-contain"
                loading="lazy"
              />
            </div>
          </CliDemoContainer>
        </section>

        {/* Features Section */}
        <section id="features" className="scroll-mt-24 max-w-6xl mx-auto px-4 sm:px-6 py-20 sm:py-24 lg:py-32">
          <div className="text-center mb-12 sm:mb-16 space-y-3 sm:space-y-4">
            <h2 className="text-3xl sm:text-4xl lg:text-5xl font-bold text-balance text-foreground">{t.featTitleA}<span className="text-transparent bg-clip-text bg-gradient-to-r from-tn-purple to-tn-cyan">{t.featTitleB}</span></h2>
            <p className="text-muted-foreground max-w-2xl mx-auto text-base sm:text-lg text-pretty">{t.featSub}</p>
          </div>

          <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6">
            {features.map((f, i) => {
              const { Icon, tone } = FEATURE_META[i];
              return (
                <Card key={f.title} className="p-6 sm:p-8 hover:bg-white/10 motion-safe:hover:-translate-y-1 sm:motion-safe:hover:-translate-y-2 transition-[transform,background-color] duration-300 group">
                  <div className={`mb-4 sm:mb-6 motion-safe:group-hover:scale-110 transition-transform ${tone}`}>
                    <Icon size={32} aria-hidden="true" className="sm:w-10 sm:h-10" />
                  </div>
                  <h3 className="text-lg sm:text-xl font-bold mb-2 sm:mb-3 text-foreground">{f.title}</h3>
                  <p className="text-sm sm:text-base text-muted-foreground leading-relaxed text-pretty">{f.desc}</p>
                </Card>
              );
            })}
          </div>
        </section>

        {/* Installation Section */}
        <section id="installation" className="scroll-mt-24 max-w-4xl mx-auto px-4 sm:px-6 py-10 sm:py-12">
          <Card className="p-6 sm:p-8 lg:p-12 rounded-2xl sm:rounded-3xl shadow-2xl relative overflow-hidden">
            <div aria-hidden="true" className="pointer-events-none absolute top-0 right-0 w-48 h-48 sm:w-64 sm:h-64 bg-tn-cyan rounded-full mix-blend-screen filter blur-[100px] sm:blur-[120px] opacity-10"></div>

            <div className="text-center">
              <h2 className="text-2xl sm:text-3xl lg:text-4xl font-bold mb-4 sm:mb-6 text-balance text-foreground">{t.instTitleA}<span className="text-tn-cyan">{t.instTitleB}</span></h2>
              <p className="text-sm sm:text-base text-muted-foreground mb-8 sm:mb-10 lg:text-lg text-pretty">{t.instSub}</p>
            </div>

            <div className="flex flex-col sm:flex-row items-center justify-between bg-black/50 border border-white/10 rounded-xl p-3 sm:p-4 max-w-2xl mx-auto font-mono text-xs sm:text-sm shadow-inner group">
              <code translate="no" className="text-tn-green break-all sm:break-normal text-left flex-1 mb-3 sm:mb-0 w-full">
                <span aria-hidden="true" className="text-tn-comment select-none mr-2 sm:mr-3">$</span>
                {INSTALL_CMD}
              </code>
              <CopyButton
                command={INSTALL_CMD}
                label={t.copy}
                copiedLabel={t.copied}
                failedLabel={t.copyFailed}
                failedShortLabel={t.copyFailedShort}
              />
            </div>
            <figure className="max-w-2xl mx-auto mt-5">
              <figcaption className="sr-only">Real captured output of mux-nf --install FiraCode</figcaption>
              <pre className="overflow-x-auto overscroll-x-contain rounded-xl border border-white/10 bg-black/50 p-3 sm:p-4 text-xs text-tn-green leading-relaxed">{REAL_INSTALL}</pre>
            </figure>
            <p className="text-center text-xs sm:text-sm text-tn-comment mt-5 sm:mt-6 font-medium">{t.instNote}</p>
          </Card>
        </section>

      </main>

      <footer className="border-t border-white/5 pt-8 pb-[max(2rem,env(safe-area-inset-bottom))] sm:pt-10 mt-6 sm:mt-10 text-center text-tn-comment text-xs sm:text-sm">
        <p className="mb-2">
          {t.footerA} <a href="https://go.dev/" target="_blank" rel="noreferrer" className="text-tn-cyan hover:text-tn-blue hover:underline transition-colors font-semibold">Go</a> + <a href="https://charm.sh/" target="_blank" rel="noreferrer" className="text-tn-purple hover:text-tn-cyan hover:underline transition-colors font-semibold">Charmbracelet</a>{t.footerB}<a href={GITHUB_AUTHOR_URL} target="_blank" rel="noreferrer" className="text-foreground hover:text-tn-blue hover:underline transition-colors font-bold">Razael</a>.
        </p>
        <p>{t.footerC}</p>
      </footer>
    </div>
  );
}
