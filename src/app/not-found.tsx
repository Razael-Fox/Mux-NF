import Link from 'next/link';
import { Card } from '@/components/ui/card';
import { buttonVariants } from '@/components/ui/button';
import { PageShell } from '@/components/site-chrome';
import { t } from '@/lib/i18n';

export default function NotFound() {
  return (
    <PageShell mainClassName="page-enter relative z-10 flex flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <Card className="w-full max-w-lg rounded-2xl p-8 text-center sm:rounded-3xl sm:p-12">
        <p className="font-mono text-xs tracking-widest text-tn-cyan uppercase">
          Error 404
        </p>
        <h1 className="mt-4 text-3xl font-extrabold tracking-tight text-balance sm:text-4xl lg:text-5xl">
          404 <span className="text-gradient">{t.notFoundTitle}</span>
        </h1>
        <p className="mx-auto mt-4 max-w-md text-sm leading-relaxed text-pretty text-muted-foreground sm:text-base">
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
    </PageShell>
  );
}
