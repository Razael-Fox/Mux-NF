import Link from 'next/link';
import { headers } from 'next/headers';
import { Card } from '@/components/ui/card';
import { buttonVariants } from '@/components/ui/button';
import { dict } from '@/lib/i18n';
import { langFromCountry } from '@/lib/geo';

export default async function NotFound() {
  const h = await headers();
  const t =
    dict[
      langFromCountry(h.get('x-vercel-ip-country') ?? h.get('cf-ipcountry'))
    ];

  return (
    <div className="relative flex min-h-dvh flex-col overflow-x-hidden bg-background font-sans text-foreground">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-0 left-1/4 h-72 w-72 rounded-full bg-tn-blue opacity-20 mix-blend-screen blur-[100px] sm:h-96 sm:w-96 sm:blur-[128px]"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute right-1/4 bottom-0 h-72 w-72 rounded-full bg-tn-purple opacity-20 mix-blend-screen blur-[100px] sm:h-96 sm:w-96 sm:blur-[128px]"
      />

      <main className="page-enter relative z-10 flex flex-1 items-center justify-center px-4 py-16 sm:px-6">
        <Card className="w-full max-w-lg rounded-2xl p-8 text-center sm:rounded-3xl sm:p-12">
          <p className="font-mono text-xs tracking-widest text-tn-cyan uppercase">
            Error 404
          </p>
          <h1 className="mt-4 text-3xl font-extrabold tracking-tight text-balance sm:text-4xl lg:text-5xl">
            404{' '}
            <span className="bg-gradient-to-r from-tn-blue to-tn-purple bg-clip-text text-transparent">
              {t.notFoundTitle}
            </span>
          </h1>
          <p className="mx-auto mt-4 max-w-md text-sm leading-relaxed text-muted-foreground text-pretty sm:text-base">
            {t.notFoundDesc}
          </p>
          <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
            <Link
              href="/"
              className={buttonVariants({ className: 'h-11 px-6 font-bold' })}
            >
              {t.notFoundHome}
            </Link>
            <Link
              href="/docs"
              className={buttonVariants({
                variant: 'secondary',
                className: 'h-11 px-6',
              })}
            >
              {t.notFoundDocs}
            </Link>
          </div>
        </Card>
      </main>

      <footer className="border-t border-white/5 py-8 text-center text-xs text-tn-comment sm:text-sm">
        {t.footerC}
      </footer>
    </div>
  );
}
