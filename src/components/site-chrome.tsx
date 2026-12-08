'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { BookOpen, Code2 } from 'reicon-react';
import { LangToggle } from '@/components/lang-toggle';
import { NavLabel, navIconClass, navItemClass } from '@/components/nav-pill';
import { dict, type Lang } from '@/lib/i18n';
import { GITHUB_AUTHOR_URL, GITHUB_URL } from '@/lib/site';

export function Glows() {
  return (
    <>
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-0 left-1/4 h-72 w-72 rounded-full bg-tn-blue opacity-20 mix-blend-screen blur-[100px] sm:h-96 sm:w-96 sm:blur-[128px] motion-safe:animate-pulse"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute right-1/4 bottom-0 h-72 w-72 rounded-full bg-tn-purple opacity-20 mix-blend-screen blur-[100px] sm:h-96 sm:w-96 sm:blur-[128px] motion-safe:animate-pulse"
        style={{ animationDelay: '2s' }}
      />
    </>
  );
}

export function SiteHeader({
  active = 'home',
  lang,
  onLangChange,
}: {
  active?: 'home' | 'docs';
  lang?: Lang;
  onLangChange?: (lang: Lang) => void;
}) {
  const [scrolled, setScrolled] = useState(false);
  const t = dict[lang ?? 'en'];

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 8);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  return (
    <header className="fixed inset-x-0 top-0 z-50 px-2 pt-[env(safe-area-inset-top)] sm:px-6">
      <nav
        aria-label="Primary"
        className="relative mx-auto mt-3 max-w-6xl sm:mt-4"
      >
        <div
          aria-hidden="true"
          className={`liquid-glass absolute inset-0 origin-top rounded-2xl transition-[opacity,transform] duration-300 ease-out ${scrolled ? 'scale-100 opacity-100' : 'scale-[0.98] opacity-0'}`}
        />
        <div className="relative flex items-center justify-between gap-2 px-2 py-2 sm:px-4 md:px-6">
          <Link
            href="/"
            className="rounded-md text-base font-bold tracking-tight text-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring sm:text-lg md:text-xl"
          >
            Mux-NF<span className="text-tn-purple">.</span>
          </Link>
          <ul className="flex items-center gap-1 text-xs font-medium sm:gap-2 sm:text-sm">
            <li className="hidden md:block">
              <Link
                href="/#features"
                className="px-2 transition-colors hover:text-tn-blue"
              >
                {t.navFeat}
              </Link>
            </li>
            <li className="hidden md:block">
              <Link
                href="/#installation"
                className="px-2 transition-colors hover:text-tn-blue"
              >
                {t.navInst}
              </Link>
            </li>
            <li>
              <Link
                href="/docs"
                aria-label="Docs"
                aria-current={active === 'docs' ? 'page' : undefined}
                className={`${navItemClass} ${active === 'docs' ? 'bg-white/5 text-tn-blue' : ''}`}
              >
                <BookOpen
                  size={18}
                  aria-hidden="true"
                  className={navIconClass}
                />
                <NavLabel>Docs</NavLabel>
              </Link>
            </li>
            {lang && onLangChange ? (
              <li>
                <LangToggle lang={lang} onChange={onLangChange} />
              </li>
            ) : null}
            <li>
              <a
                href={GITHUB_URL}
                target="_blank"
                rel="noreferrer"
                aria-label="GitHub"
                className={navItemClass}
              >
                <Code2 size={18} aria-hidden="true" className={navIconClass} />
                <NavLabel>GitHub</NavLabel>
              </a>
            </li>
          </ul>
        </div>
      </nav>
    </header>
  );
}

export function SiteFooter({ lang }: { lang: Lang }) {
  const t = dict[lang];
  return (
    <footer className="border-t border-white/5 pt-8 pb-[max(2rem,env(safe-area-inset-bottom))] text-center text-xs text-tn-comment sm:pt-10 sm:text-sm">
      <p className="mb-2">
        {t.footerA}{' '}
        <a
          href="https://go.dev/"
          target="_blank"
          rel="noreferrer"
          className="font-semibold text-tn-cyan transition-colors hover:text-tn-blue hover:underline"
        >
          Go
        </a>{' '}
        +{' '}
        <a
          href="https://charm.sh/"
          target="_blank"
          rel="noreferrer"
          className="font-semibold text-tn-purple transition-colors hover:text-tn-cyan hover:underline"
        >
          Charmbracelet
        </a>
        {t.footerB}
        <a
          href={GITHUB_AUTHOR_URL}
          target="_blank"
          rel="noreferrer"
          className="font-bold text-foreground transition-colors hover:text-tn-blue hover:underline"
        >
          Razael
        </a>
        .
      </p>
      <p>{t.footerC}</p>
    </footer>
  );
}
