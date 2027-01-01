'use client';

import { BaseLink } from '@/components/base-link';
import { usePathname } from 'next/navigation';
import { logicalPath } from '@/lib/site';
import { PageShell } from '@/components/site-chrome';
import { t } from '@/lib/i18n';

const commandLink =
  'group flex w-fit items-center gap-2 rounded font-mono text-sm text-foreground outline-none transition-colors hover:text-tn-cyan focus-visible:ring-3 focus-visible:ring-ring';

export default function NotFound() {
  const pathname = logicalPath(usePathname() || '/');
  return (
    <PageShell mainClassName="page-enter relative z-10 flex flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div className="w-full max-w-xl overflow-hidden rounded-2xl border border-white/10 bg-black/60 shadow-2xl sm:rounded-3xl">
        <div className="flex items-center gap-2 border-b border-white/10 px-4 py-3">
          <span className="size-3 rounded-full bg-tn-orange/80" />
          <span className="size-3 rounded-full bg-tn-yellow/80" />
          <span className="size-3 rounded-full bg-tn-green/80" />
          <span className="ml-2 font-mono text-xs text-muted-foreground">
            mux-nf ~ 404
          </span>
        </div>
        <div className="p-6 font-mono text-sm leading-relaxed sm:p-8">
          <p>
            <span className="text-tn-green">$</span> mux-nf open {pathname}
          </p>
          <p className="mt-2 text-tn-orange">{t.notFoundTitle}</p>
          <p className="mt-2 text-muted-foreground">{t.notFoundDesc}</p>
          <div className="mt-6 space-y-2">
            <BaseLink href="/" className={commandLink}>
              <span className="text-tn-green">$</span>
              <span className="underline-offset-4 group-hover:underline">
                {t.notFoundHome}
              </span>
            </BaseLink>
            <BaseLink href="/docs" className={commandLink}>
              <span className="text-tn-green">$</span>
              <span className="underline-offset-4 group-hover:underline">
                {t.notFoundDocs}
              </span>
            </BaseLink>
            <p className="flex items-center gap-2 text-muted-foreground">
              <span className="text-tn-green">$</span>
              <span
                aria-hidden
                className="inline-block h-4 w-2 bg-tn-comment motion-safe:animate-pulse"
              />
            </p>
          </div>
        </div>
      </div>
    </PageShell>
  );
}
