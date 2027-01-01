'use client';

import { useEffect, useRef, useState, type ReactNode } from 'react';
import { BaseLink } from '@/components/base-link';
import { usePathname } from 'next/navigation';
import { cn } from 'cn';
import {
  BookOpen,
  Code2,
  History,
  House,
  Menu,
  TerminalSquare,
  X,
} from 'reicon-react';
import { t } from '@/lib/i18n';
import { GITHUB_AUTHOR_URL, GITHUB_URL, logicalPath } from '@/lib/site';

const rowClass =
  'flex h-11 items-center gap-3 rounded-lg px-3 text-base font-medium text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring';
const activeRowClass = 'bg-white/5 text-tn-blue';
const iconBtnClass =
  'grid h-11 w-11 shrink-0 place-items-center rounded-lg text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring';

export function SiteHeader() {
  const pathname = logicalPath(usePathname() || '/');
  const [open, setOpen] = useState(false);
  const [closing, setClosing] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  // Close on navigation (state adjusted during render, per React docs).
  const [prevPath, setPrevPath] = useState(pathname);
  if (pathname !== prevPath) {
    setPrevPath(pathname);
    if (open) setOpen(false);
  }

  const close = () => {
    if (closing) return;
    const reduced = window.matchMedia(
      '(prefers-reduced-motion: reduce)'
    ).matches;
    if (reduced) {
      dialogRef.current?.close();
      setOpen(false);
      return;
    }
    setClosing(true);
    timer.current = setTimeout(() => {
      dialogRef.current?.close();
      setOpen(false);
      setClosing(false);
    }, 180);
  };

  useEffect(() => {
    if (!open) return;
    const dialog = dialogRef.current;
    dialog?.showModal();
    closeRef.current?.focus();
    return () => {
      clearTimeout(timer.current);
      if (dialog?.open) dialog.close();
    };
  }, [open]);

  const subRowClass = (href: string) =>
    `${rowClass} text-sm sm:text-base ${pathname === href ? activeRowClass : ''}`;

  // Native <dialog>: focus trap, Esc, backdrop and focus restore come free.
  return (
    <>
      <div className="fixed inset-x-0 top-0 z-40 border-b border-white/5 bg-background/90 pt-[env(safe-area-inset-top)]">
        <header className="mx-auto flex h-16 max-w-6xl items-center gap-2 px-4 sm:px-6">
          <button
            type="button"
            onClick={() => setOpen(true)}
            aria-label="Open navigation menu"
            aria-expanded={open}
            aria-controls="site-drawer"
            className={iconBtnClass}
          >
            <Menu size={22} aria-hidden="true" />
          </button>
          <BaseLink
            href="/"
            className="rounded-md text-lg font-bold tracking-tight text-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring"
          >
            Mux-NF<span className="text-tn-purple">.</span>
          </BaseLink>
          <a
            href={GITHUB_URL}
            target="_blank"
            rel="noreferrer"
            aria-label="GitHub (opens in new tab)"
            className={cn(iconBtnClass, 'ml-auto hover:text-tn-blue')}
          >
            <Code2 size={20} aria-hidden="true" />
          </a>
        </header>
      </div>

      {open ? (
        <dialog
          ref={dialogRef}
          id="site-drawer"
          aria-label="Navigation menu"
          onCancel={(e) => {
            e.preventDefault();
            close();
          }}
          onClick={(e) => {
            if (e.target === e.currentTarget) close();
          }}
          className={cn(
            'fixed inset-y-0 left-0 z-50 m-0 flex h-full w-72 max-w-[85vw] flex-col border-r border-white/10 bg-card p-0 shadow-2xl outline-none backdrop:bg-black/60',
            closing
              ? 'animate-out slide-out-to-left duration-200 ease-out'
              : 'animate-in slide-in-from-left duration-200 ease-out'
          )}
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
              className={iconBtnClass}
            >
              <X size={22} aria-hidden="true" />
            </button>
          </div>

          <nav
            aria-label="Primary"
            className="flex flex-col gap-1 overflow-y-auto overscroll-contain p-4"
          >
            <BaseLink
              href="/"
              aria-current={pathname === '/' ? 'page' : undefined}
              onClick={close}
              className={`${rowClass} ${pathname === '/' ? activeRowClass : ''}`}
            >
              <House size={20} aria-hidden="true" className="shrink-0" />
              Home
            </BaseLink>

            <p className="px-3 pt-3 pb-1 font-mono text-xs tracking-widest text-tn-comment uppercase">
              Docs
            </p>
            <ul className="ml-4 flex flex-col gap-1 border-l border-white/10 pl-2">
              <li>
                <BaseLink
                  href="/docs"
                  aria-current={pathname === '/docs' ? 'page' : undefined}
                  onClick={close}
                  className={subRowClass('/docs')}
                >
                  <BookOpen size={20} aria-hidden="true" className="shrink-0" />
                  Build from source
                </BaseLink>
              </li>
              <li>
                <BaseLink
                  href="/docs/headless"
                  aria-current={
                    pathname === '/docs/headless' ? 'page' : undefined
                  }
                  onClick={close}
                  className={subRowClass('/docs/headless')}
                >
                  <TerminalSquare
                    size={20}
                    aria-hidden="true"
                    className="shrink-0"
                  />
                  Headless CLI
                </BaseLink>
              </li>
            </ul>

            <BaseLink
              href="/changelog"
              aria-current={pathname === '/changelog' ? 'page' : undefined}
              onClick={close}
              className={`${rowClass} mt-2 ${pathname === '/changelog' ? activeRowClass : ''}`}
            >
              <History size={20} aria-hidden="true" className="shrink-0" />
              Changelog
            </BaseLink>
          </nav>
        </dialog>
      ) : null}
    </>
  );
}

export function SiteFooter() {
  return (
    <footer className="border-t border-white/5 pt-8 pb-[max(2rem,env(safe-area-inset-bottom))] text-center text-xs text-tn-comment sm:pt-10 sm:text-sm">
      <p className="mb-2">
        {t.footerA}
        <a
          href="https://go.dev/"
          target="_blank"
          rel="noreferrer"
          className="font-semibold text-tn-cyan transition-colors hover:text-tn-blue hover:underline focus-visible:ring-3 focus-visible:ring-ring focus-visible:outline-none"
        >
          Go<span className="sr-only"> (opens in new tab)</span>
        </a>{' '}
        +{' '}
        <a
          href="https://charm.sh/"
          target="_blank"
          rel="noreferrer"
          className="font-semibold text-tn-purple transition-colors hover:text-tn-cyan hover:underline focus-visible:ring-3 focus-visible:ring-ring focus-visible:outline-none"
        >
          Charmbracelet<span className="sr-only"> (opens in new tab)</span>
        </a>
        {t.footerB}
        <a
          href={GITHUB_AUTHOR_URL}
          target="_blank"
          rel="noreferrer"
          className="font-bold text-foreground transition-colors hover:text-tn-blue hover:underline focus-visible:ring-3 focus-visible:ring-ring focus-visible:outline-none"
        >
          Razael<span className="sr-only"> (opens in new tab)</span>
        </a>
        .
      </p>
      <p>{t.footerC}</p>
    </footer>
  );
}

/** Shared chrome for content pages: header, skip link, main column, footer. */
export function PageShell({
  children,
  mainClassName,
}: {
  children: ReactNode;
  mainClassName?: string;
}) {
  return (
    <div className="relative flex min-h-dvh flex-col overflow-x-hidden bg-background font-sans text-foreground">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-[100] focus:rounded-md focus:border focus:border-ring focus:bg-background focus:p-2 focus:text-foreground"
      >
        Skip to content
      </a>
      <SiteHeader />
      <main
        id="main"
        className={
          mainClassName ??
          'page-enter relative z-10 mx-auto w-full max-w-3xl flex-1 px-4 pt-24 pb-12 sm:px-6 sm:pt-32 sm:pb-16'
        }
      >
        {children}
      </main>
      <SiteFooter />
    </div>
  );
}
