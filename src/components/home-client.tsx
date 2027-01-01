import Image from 'next/image';
import { ShieldCheck, Bolt, Palette, Save } from 'reicon-react';
import { buttonVariants } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { CopyButton } from '@/components/copy-button';
import { ShellCode } from '@/components/prose';
import { SiteFooter, SiteHeader } from '@/components/site-chrome';
import { t } from '@/lib/i18n';
import { INSTALL_CMD } from '@/lib/site';

// Asset props stay unprefixed for next/image so the optimizer can resolve the
// public file on the server; assetPrefix renders the browser URL under /t/mux-nf.
import { REAL_INSTALL } from '@/lib/transcripts';

const features = [
  {
    Icon: ShieldCheck,
    tone: 'text-tn-blue',
    title: t.feat1,
    desc: t.feat1Desc,
  },
  { Icon: Bolt, tone: 'text-tn-yellow', title: t.feat2, desc: t.feat2Desc },
  {
    Icon: Palette,
    tone: 'text-tn-purple',
    title: t.feat3,
    desc: t.feat3Desc,
  },
  { Icon: Save, tone: 'text-tn-green', title: t.feat4, desc: t.feat4Desc },
];

export function HomeClient() {
  return (
    <div className="relative min-h-dvh overflow-x-hidden bg-background font-sans text-foreground">
      {/* Skip link */}
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-[100] focus:rounded-md focus:border focus:border-ring focus:bg-background focus:p-2 focus:text-foreground"
      >
        Skip to content
      </a>

      <SiteHeader />

      <main id="main" className="page-enter relative z-10">
        {/* Hero Section */}
        <section className="bg-tn-blue/[0.08]">
          <div className="mx-auto flex min-h-[70svh] max-w-4xl flex-col items-center justify-center gap-6 px-4 pt-24 pb-16 text-center sm:px-6 sm:pt-32 sm:pb-20 sm:gap-8">
            <h1 className="text-4xl leading-[1.1] font-extrabold tracking-tight text-balance text-foreground sm:text-5xl lg:text-6xl xl:text-7xl">
              {t.heroTitleA} <br className="hidden sm:block" />
              <span className="text-gradient">{t.heroTitleB}</span>
              {t.heroTitleC}
            </h1>
            <p className="max-w-xl text-base leading-relaxed text-pretty text-muted-foreground sm:text-lg">
              {t.heroSub}
            </p>
            <div className="flex flex-col flex-wrap justify-center gap-4 pt-2 sm:flex-row">
              <a
                href="#installation"
                className={buttonVariants({
                  className:
                    'h-11 px-6 font-bold shadow-[0_0_20px_rgba(122,162,247,0.3)] sm:px-8',
                })}
              >
                {t.btnInstall}
              </a>
              <a
                href="#features"
                className={buttonVariants({
                  variant: 'secondary',
                  className: 'h-11 px-6 font-medium',
                })}
              >
                {t.btnFeat}
              </a>
            </div>
          </div>
        </section>

        {/* Screenshots Section */}
        <section className="bg-tn-purple/[0.08]">
          <div className="mx-auto max-w-6xl px-4 py-10 sm:px-6 sm:py-12">
            <h2 className="sr-only">Screenshots</h2>
            <Card
              role="group"
              aria-label="Mux-NF terminal screenshots"
              className="min-w-0 gap-4 overflow-hidden rounded-xl border border-border bg-card p-4 shadow-none sm:p-5"
            >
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
            </Card>
          </div>
        </section>

        {/* Features Section */}
        <section id="features" className="scroll-mt-24 bg-tn-cyan/[0.08]">
          <div className="mx-auto max-w-6xl px-4 py-20 sm:px-6 sm:py-24 lg:py-32">
            <div className="mb-12 space-y-3 text-center sm:mb-16 sm:space-y-4">
              <h2 className="text-3xl font-bold text-balance text-foreground sm:text-4xl lg:text-5xl">
                {t.featTitleA}
                <span className="text-gradient">{t.featTitleB}</span>
              </h2>
              <p className="mx-auto max-w-2xl text-base text-pretty text-muted-foreground sm:text-lg">
                {t.featSub}
              </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-2 sm:gap-6 lg:grid-cols-4">
              {features.map((f) => {
                const { Icon } = f;
                return (
                  <Card
                    key={f.title}
                    className="group p-6 transition-[transform,background-color] duration-200 ease-out motion-safe:[@media(hover:hover)]:hover:-translate-y-1 hover:bg-white/10 sm:p-8 sm:motion-safe:[@media(hover:hover)]:hover:-translate-y-2"
                  >
                    <div
                      className={`mb-4 transition-transform duration-200 ease-out motion-safe:group-hover:scale-110 sm:mb-6 ${f.tone}`}
                    >
                      <Icon
                        size={32}
                        aria-hidden="true"
                        className="sm:h-10 sm:w-10"
                      />
                    </div>
                    <h3 className="mb-2 text-lg font-bold text-foreground sm:mb-3 sm:text-xl">
                      {f.title}
                    </h3>
                    <p className="text-sm leading-relaxed text-pretty text-muted-foreground sm:text-base">
                      {f.desc}
                    </p>
                  </Card>
                );
              })}
            </div>
          </div>
        </section>

        {/* Installation Section */}
        <section id="installation" className="scroll-mt-24 bg-tn-green/[0.08]">
          <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6 sm:py-12">
            <Card className="relative overflow-hidden rounded-2xl p-6 shadow-2xl sm:rounded-3xl sm:p-8 lg:p-12">
              <div className="text-center">
                <h2 className="mb-4 text-2xl font-bold text-balance text-foreground sm:mb-6 sm:text-3xl lg:text-4xl">
                  {t.instTitleA}
                  <span className="text-tn-cyan">{t.instTitleB}</span>
                </h2>
                <p className="mb-8 text-sm text-pretty text-muted-foreground sm:mb-10 sm:text-base lg:text-lg">
                  {t.instSub}
                </p>
              </div>

              <div className="group mx-auto flex max-w-2xl flex-col items-center justify-between rounded-xl border border-white/10 bg-black/50 p-3 font-mono text-xs shadow-inner sm:flex-row sm:p-4 sm:text-sm">
                <code
                  translate="no"
                  className="mb-3 w-full flex-1 text-left break-all text-foreground sm:mb-0 sm:break-normal"
                >
                  <span
                    aria-hidden="true"
                    className="mr-2 text-tn-comment select-none sm:mr-3"
                  >
                    $
                  </span>
                  <ShellCode code={INSTALL_CMD} />
                </code>
                <CopyButton
                  command={INSTALL_CMD}
                  label={t.copy}
                  copiedLabel={t.copied}
                  failedLabel={t.copyFailed}
                  failedShortLabel={t.copyFailedShort}
                />
              </div>
              <figure className="mx-auto mt-5 max-w-2xl">
                <figcaption className="sr-only">
                  Real captured output of mux-nf --install FiraCode
                </figcaption>
                <pre className="overflow-x-auto overscroll-x-contain rounded-xl border border-white/10 bg-black/50 p-3 text-xs leading-relaxed text-foreground sm:p-4">
                  {REAL_INSTALL}
                </pre>
              </figure>
              <p className="mt-5 text-center text-xs font-medium text-tn-comment sm:mt-6 sm:text-sm">
                {t.instNote}
              </p>
            </Card>
          </div>
        </section>
      </main>

      <SiteFooter />
    </div>
  );
}
