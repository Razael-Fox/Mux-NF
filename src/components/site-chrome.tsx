'use client';

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import {
  BookOpen,
  ChevronDown,
  Code2,
  House,
  Menu,
  TerminalSquare,
  X,
} from 'reicon-react';
import { LangToggle } from '@/components/lang-toggle';
import { dict, type Lang } from '@/lib/i18n';
import { GITHUB_AUTHOR_URL, GITHUB_URL } from '@/lib/site';

const rowClass =
  'flex h-11 items-center gap-3 rounded-lg px-3 text-base font-medium text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring';
const activeRowClass = 'bg-white/5 text-tn-blue';

export function SiteHeader({
  lang,
  onLangChange,
}: {
  lang?: Lang;
  onLangChange?: (lang: Lang) => void;
}) {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const [docsOpen, setDocsOpen] = useState(
    () => pathname?.startsWith('/docs') ?? false
  );
  const triggerRef = useRef<HTMLButtonElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    setOpen(false);
  }, [pathname]);

  useEffect(() => {
    if (pathname?.startsWith('/docs')) setDocsOpen(true);
  }, [pathname]);

  useEffect(() => {
    if (!open) return;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    closeRef.current?.focus();
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false);
        triggerRef.current?.focus();
      }
    };
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.body.style.overflow = prevOverflow;
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  const close = () => {
    setOpen(false);
    triggerRef.current?.focus();
  };

  const subRowClass = (href: string) =>
    `${rowClass} text-sm sm:text-base ${pathname === href ? activeRowClass : ''}`;

  return (
    <>
      <header className="fixed inset-x-0 top-0 z-40 border-b border-white/5 bg-background/90 pt-[env(safe-area-inset-top)]">
        <div className="mx-auto flex h-16 max-w-6xl items-center gap-2 px-4 sm:px-6">
          <button
            ref={triggerRef}
            type="button"
            onClick={() => setOpen(true)}
            aria-label="Open navigation menu"
            aria-expanded={open}
            aria-controls="site-drawer"
            className="grid h-11 w-11 shrink-0 place-items-center rounded-lg text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring"
          >
            <Menu size={22} aria-hidden="true" />
          </button>
          <Link
            href="/"
            className="rounded-md text-lg font-bold tracking-tight text-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring"
          >
            Mux-NF<span className="text-tn-purple">.</span>
          </Link>
          <a
            href={GITHUB_URL}
            target="_blank"
            rel="noreferrer"
            aria-label="GitHub"
            className="ml-auto grid h-11 w-11 shrink-0 place-items-center rounded-lg text-foreground outline-none transition-colors hover:bg-white/5 hover:text-tn-blue focus-visible:ring-3 focus-visible:ring-ring"
          >
            <Code2 size={20} aria-hidden="true" />
          </a>
        </div>
      </header>

      {open ? (
        <>
          <div
            aria-hidden="true"
            onClick={close}
            className="fixed inset-0 z-50 bg-black/60 animate-in fade-in duration-200"
          />
          <div
            id="site-drawer"
            className="fixed inset-y-0 left-0 z-50 flex w-72 max-w-[85vw] flex-col border-r border-white/10 bg-card shadow-2xl animate-in slide-in-from-left duration-200"
          >
            <div className="flex items-center justify-between px-4 pt-[max(1rem,env(safe-area-inset-top))]">
              <span className="text-lg font-bold tracking-tight text-foreground">
                Mux-NF<span className="text-tn-purple">.</span>
              </span>
              <button
                ref={closeRef}
                type="button"
                onClick={close}
                aria-label="Close navigation menu"
                className="grid h-11 w-11 shrink-0 place-items-center rounded-lg text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring"
              >
                <X size={22} aria-hidden="true" />
              </button>
            </div>

            <nav
              aria-label="Primary"
              className="flex flex-col gap-1 overflow-y-auto overscroll-contain p-4"
            >
              <Link
                href="/"
                aria-current={pathname === '/' ? 'page' : undefined}
                onClick={() => setOpen(false)}
                className={`${rowClass} ${pathname === '/' ? activeRowClass : ''}`}
              >
                <House size={20} aria-hidden="true" className="shrink-0" />
                Home
              </Link>

              <button
                type="button"
                aria-expanded={docsOpen}
                aria-controls="docs-submenu"
                onClick={() => setDocsOpen((v) => !v)}
                className="flex h-11 w-full items-center gap-3 rounded-lg px-3 text-left text-base font-medium text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring"
              >
                <BookOpen size={20} aria-hidden="true" className="shrink-0" />
                Docs
                <ChevronDown
                  size={18}
                  aria-hidden="true"
                  className={`ml-auto shrink-0 transition-transform duration-200 ease-out ${docsOpen ? 'rotate-180' : ''}`}
                />
              </button>
              {docsOpen ? (
                <ul
                  id="docs-submenu"
                  className="ml-4 flex flex-col gap-1 border-l border-white/10 pl-2"
                >
                  <li>
                    <Link
                      href="/docs"
                      aria-current={pathname === '/docs' ? 'page' : undefined}
                      onClick={() => setOpen(false)}
                      className={subRowClass('/docs')}
                    >
                      Build from source
                    </Link>
                  </li>
                  <li>
                    <Link
                      href="/docs/headless"
                      aria-current={
                        pathname === '/docs/headless' ? 'page' : undefined
                      }
                      onClick={() => setOpen(false)}
                      className={subRowClass('/docs/headless')}
                    >
                      <TerminalSquare
                        size={20}
                        aria-hidden="true"
                        className="shrink-0"
                      />
                      Headless CLI
                    </Link>
                  </li>
                </ul>
              ) : null}
            </nav>

            {lang && onLangChange ? (
              <div className="mt-auto border-t border-white/10 p-4">
                <LangToggle lang={lang} onChange={onLangChange} />
              </div>
            ) : null}
          </div>
        </>
      ) : null}
    </>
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
