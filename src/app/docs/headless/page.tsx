import type { Metadata } from 'next';
import Link from 'next/link';
import { SiteFooter, SiteHeader } from '@/components/site-chrome';
import { GITHUB_URL } from '@/lib/site';

const title = 'Use Mux-NF headlessly';
const description =
  'Script Mux-NF: install fonts non-interactively, list fonts and cached faces, clear the cache, update, and back up or import a profile with JSON output and documented exit codes.';

export const metadata: Metadata = {
  title,
  description,
  alternates: { canonical: '/docs/headless' },
  openGraph: {
    type: 'article',
    url: '/docs/headless',
    siteName: 'Mux-NF',
    title,
    description,
  },
};

function CodeBlock({ children }: { children: string }) {
  return (
    <pre className="overflow-x-auto overscroll-x-contain rounded-xl border border-white/10 bg-black/50 p-4 text-xs leading-relaxed text-tn-green sm:text-sm">
      <code translate="no">{children}</code>
    </pre>
  );
}

function SectionTitle({ children }: { children: React.ReactNode }) {
  return (
    <h2 className="mb-3 text-xl font-bold text-foreground sm:text-2xl">
      {children}
    </h2>
  );
}

export default function HeadlessDocsPage() {
  return (
    <div className="relative flex min-h-dvh flex-col overflow-x-hidden bg-background font-sans text-foreground">
      <SiteHeader />

      <main
        lang="en"
        className="page-enter relative z-10 mx-auto w-full max-w-3xl flex-1 px-4 pt-24 pb-12 sm:px-6 sm:pt-32 sm:pb-16"
      >
        <nav
          className="mb-6 font-mono text-xs text-tn-comment"
          aria-label="Breadcrumb"
        >
          <Link href="/docs" className="text-tn-blue hover:underline">
            Docs
          </Link>{' '}
          / <span className="text-foreground">Headless CLI</span>
        </nav>

        <p className="mb-3 font-mono text-xs uppercase tracking-widest text-tn-cyan">
          Documentation
        </p>
        <h1 className="text-3xl font-extrabold tracking-tight text-balance sm:text-4xl lg:text-5xl">
          Use Mux-NF headlessly
        </h1>
        <p className="mt-4 max-w-2xl text-base leading-relaxed text-muted-foreground text-pretty sm:text-lg">
          Run Mux-NF without the TUI to install fonts, list what is available or
          cached, update the binary, and back up or restore your profile from
          scripts and automation. Every command below works the same on Termux,
          macOS, and Linux.
        </p>

        <section className="mt-12">
          <SectionTitle>Install fonts non-interactively</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Pass one or more font names to{' '}
            <code className="font-mono text-tn-cyan">-i/--install</code> (or its
            alias <code className="font-mono text-tn-cyan">-f/--font</code>).
            Lists are comma-separated, and bare arguments are treated as font
            names too.
          </p>
          <CodeBlock>{`mux-nf --install FiraCode
mux-nf --font "FiraCode,JetBrainsMono"
mux-nf FiraCode Meslo JetBrainsMono`}</CodeBlock>
          <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Names are matched case-insensitively: an exact name first, then a{' '}
            <code className="font-mono text-tn-cyan">.zip</code> suffix, then a
            prefix match. So{' '}
            <code className="font-mono text-tn-cyan">Fira</code> matches{' '}
            <code className="font-mono text-tn-cyan">FiraCode.zip</code>. If
            nothing matches, Mux-NF prints a warning to stderr and exits
            non-zero.
          </p>
        </section>

        <section className="mt-10">
          <SectionTitle>List fonts and cached faces</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Call <code className="font-mono text-tn-cyan">--install</code> or{' '}
            <code className="font-mono text-tn-cyan">-f</code> with no font name
            to print the available fonts and exit.{' '}
            <code className="font-mono text-tn-cyan">--faces</code> lists the
            faces already cached locally, with their archive and size.
          </p>
          <CodeBlock>{`mux-nf --install     # or: mux-nf -f
mux-nf --faces
mux-nf --faces Fira  # filter by name, archive, or face`}</CodeBlock>
          <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Add <code className="font-mono text-tn-cyan">--json</code> to{' '}
            <code className="font-mono text-tn-cyan">--faces</code> for
            machine-readable output.
          </p>
        </section>

        <section className="mt-10">
          <SectionTitle>Clear the cache</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            <code className="font-mono text-tn-cyan">-c</code>,{' '}
            <code className="font-mono text-tn-cyan">--cache</code>, and{' '}
            <code className="font-mono text-tn-cyan">--clear</code> are the same
            option: they clear the font cache before proceeding. Combine with an
            install to force a fresh download.
          </p>
          <CodeBlock>{`mux-nf --clear
mux-nf --clear --install FiraCode`}</CodeBlock>
        </section>

        <section className="mt-10">
          <SectionTitle>Update and version</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            <code className="font-mono text-tn-cyan">--check-update</code> only
            reports whether a newer release exists;{' '}
            <code className="font-mono text-tn-cyan">-u/--update</code>{' '}
            downloads and replaces the running binary.{' '}
            <code className="font-mono text-tn-cyan">-v/--version</code> prints
            the version and platform.
          </p>
          <CodeBlock>{`mux-nf --check-update
mux-nf --update
mux-nf --version`}</CodeBlock>
        </section>

        <section className="mt-10">
          <SectionTitle>Back up and import a profile</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            On Termux, clearing app storage wipes the installed fonts, so keep a
            backup somewhere outside it, such as{' '}
            <code className="font-mono text-tn-cyan">/sdcard/Download</code>.{' '}
            <code className="font-mono text-tn-cyan">--backup --out DIR</code>{' '}
            exports the selected faces to a portable zip. Export copies the
            files, it never moves them, so your fonts stay installed. The folder
            is remembered in{' '}
            <code className="font-mono text-tn-cyan">config.json</code> and used
            next time you omit{' '}
            <code className="font-mono text-tn-cyan">--out</code>.
          </p>
          <CodeBlock>{`mux-nf --faces
mux-nf --backup --out /sdcard/Download/mux-nf-backup
mux-nf --backup --faces FiraCodeNerdFont-Regular.ttf \\
  --out /sdcard/Download/mux-nf-backup --yes`}</CodeBlock>
          <p className="mt-4 mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            <code className="font-mono text-tn-cyan">--faces</code> filters
            which faces are backed up or imported.{' '}
            <code className="font-mono text-tn-cyan">--import FILE</code>{' '}
            re-applies a backup zip, restoring the manifest&apos;s active face
            last so it ends up selected.
          </p>
          <CodeBlock>{`mux-nf --import /sdcard/Download/mux-nf-backup/mux-nf-backup-20261209-1245.zip --yes
mux-nf --import backup.zip --faces FiraCodeNerdFont-Regular.ttf --json`}</CodeBlock>
          <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Pass <code className="font-mono text-tn-cyan">--yes</code> (or{' '}
            <code className="font-mono text-tn-cyan">-y</code>) to skip prompts.
            It is required when stdin is not a terminal, such as in CI or a
            pipe.
          </p>
        </section>

        <section className="mt-10">
          <SectionTitle>Scripting</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Errors and warnings go to stderr, so normal output stays clean when
            redirected. <code className="font-mono text-tn-cyan">--json</code>{' '}
            gives machine-readable output for{' '}
            <code className="font-mono text-tn-cyan">--faces</code>,{' '}
            <code className="font-mono text-tn-cyan">--backup</code>, and{' '}
            <code className="font-mono text-tn-cyan">--import</code>:
          </p>
          <CodeBlock>{`mux-nf --faces --json | jq '.data[].name'
mux-nf --backup --out "$HOME/backups" --yes --json > backup.json`}</CodeBlock>
        </section>

        <section className="mt-10">
          <SectionTitle>Exit codes</SectionTitle>
          <ul className="list-disc space-y-2 pl-5 text-sm leading-relaxed text-muted-foreground sm:text-base">
            <li>
              <code className="font-mono text-tn-green">0</code> success.
            </li>
            <li>
              <code className="font-mono text-tn-yellow">1</code> runtime
              failure.
            </li>
            <li>
              <code className="font-mono text-tn-yellow">2</code> invalid
              arguments.
            </li>
            <li>
              <code className="font-mono text-tn-yellow">3</code> not found.
            </li>
            <li>
              <code className="font-mono text-tn-yellow">4</code> permission
              denied.
            </li>
            <li>
              <code className="font-mono text-tn-purple">78</code> unreadable{' '}
              <code className="font-mono text-tn-cyan">config.json</code>.
            </li>
          </ul>
        </section>

        <div className="mt-12 flex flex-wrap gap-4 border-t border-white/5 pt-8">
          <Link
            href="/docs"
            className="text-sm font-semibold text-tn-blue hover:underline"
          >
            Back to docs
          </Link>
          <a
            href={`${GITHUB_URL}#readme`}
            className="text-sm font-semibold text-tn-purple hover:underline"
          >
            Read the full README on GitHub
          </a>
        </div>
      </main>

      <SiteFooter lang="en" />
    </div>
  );
}
