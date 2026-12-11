import type { Metadata } from 'next';
import { PageShell } from '@/components/site-chrome';
import {
  Code,
  CodeBlock,
  FooterLinks,
  ProseLink,
  SectionTitle,
} from '@/components/prose';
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

export default function HeadlessDocsPage() {
  return (
    <PageShell>
      <nav
        className="mb-6 font-mono text-xs text-tn-comment"
        aria-label="Breadcrumb"
      >
        <ProseLink href="/docs">Docs</ProseLink> /{' '}
        <span className="text-foreground">Headless CLI</span>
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
          Pass one or more font names to <Code>-i/--install</Code> (or its alias{' '}
          <Code>-f/--font</Code>). Lists are comma-separated, and bare arguments
          are treated as font names too.
        </p>
        <CodeBlock>{`mux-nf --install FiraCode
mux-nf --font "FiraCode,JetBrainsMono"
mux-nf FiraCode Meslo JetBrainsMono`}</CodeBlock>
        <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          Names are matched case-insensitively: an exact name first, then a{' '}
          <Code>.zip</Code> suffix, then a prefix match. So <Code>Fira</Code>{' '}
          matches <Code>FiraCode.zip</Code>. If nothing matches, Mux-NF prints a
          warning to stderr and exits non-zero.
        </p>
      </section>

      <section className="mt-10">
        <SectionTitle>List fonts and cached faces</SectionTitle>
        <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          Call <Code>--install</Code> or <Code>-f</Code> with no font name to
          print the available fonts and exit. <Code>--faces</Code> lists the
          faces already cached locally, with their archive and size.
        </p>
        <CodeBlock>{`mux-nf --install     # or: mux-nf -f
mux-nf --faces
mux-nf --faces Fira  # filter by name, archive, or face`}</CodeBlock>
        <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          Add <Code>--json</Code> to <Code>--faces</Code> for machine-readable
          output.
        </p>
      </section>

      <section className="mt-10">
        <SectionTitle>Clear the cache</SectionTitle>
        <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          <Code>-c</Code>, <Code>--cache</Code>, and <Code>--clear</Code> are
          the same option: they clear the font cache before proceeding. Combine
          with an install to force a fresh download.
        </p>
        <CodeBlock>{`mux-nf --clear
mux-nf --clear --install FiraCode`}</CodeBlock>
      </section>

      <section className="mt-10">
        <SectionTitle>Update and version</SectionTitle>
        <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          <Code>--check-update</Code> only reports whether a newer release
          exists; <Code>-u/--update</Code> downloads and replaces the running
          binary. <Code>-v/--version</Code> prints the version and platform.
        </p>
        <CodeBlock>{`mux-nf --check-update
mux-nf --update
mux-nf --version`}</CodeBlock>
      </section>

      <section className="mt-10">
        <SectionTitle>Back up and import a profile</SectionTitle>
        <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          On Termux, clearing app storage wipes the installed fonts, so keep a
          backup somewhere outside it, such as <Code>/sdcard/Download</Code>.{' '}
          <Code>--backup --out DIR</Code> exports the selected faces to a
          portable zip. Export copies the files, it never moves them, so your
          fonts stay installed. The folder is remembered in{' '}
          <Code>config.json</Code> and used next time you omit{' '}
          <Code>--out</Code>.
        </p>
        <CodeBlock>{`mux-nf --faces
mux-nf --backup --out /sdcard/Download/mux-nf-backup
mux-nf --backup --faces FiraCodeNerdFont-Regular.ttf \\
  --out /sdcard/Download/mux-nf-backup --yes`}</CodeBlock>
        <p className="mt-4 mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          <Code>--faces</Code> filters which faces are backed up or imported.{' '}
          <Code>--import FILE</Code> re-applies a backup zip, restoring the
          manifest&apos;s active face last so it ends up selected.
        </p>
        <CodeBlock>{`mux-nf --import /sdcard/Download/mux-nf-backup/mux-nf-backup-20261209-1245.zip --yes
mux-nf --import backup.zip --faces FiraCodeNerdFont-Regular.ttf --json`}</CodeBlock>
        <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          Pass <Code>--yes</Code> (or <Code>-y</Code>) to skip prompts. It is
          required when stdin is not a terminal, such as in CI or a pipe.
        </p>
      </section>

      <section className="mt-10">
        <SectionTitle>Scripting</SectionTitle>
        <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          Errors and warnings go to stderr, so normal output stays clean when
          redirected. <Code>--json</Code> gives machine-readable output for{' '}
          <Code>--faces</Code>, <Code>--backup</Code>, and <Code>--import</Code>
          :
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
            <code className="font-mono text-tn-yellow">1</code> runtime failure.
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
            <Code>config.json</Code>.
          </li>
        </ul>
      </section>

      <FooterLinks>
        <ProseLink href="/docs" className="text-sm font-semibold">
          Back to docs
        </ProseLink>
        <ProseLink
          external
          href={`${GITHUB_URL}#readme`}
          tone="text-tn-purple"
          className="text-sm font-semibold"
        >
          Read the full README on GitHub
        </ProseLink>
      </FooterLinks>
    </PageShell>
  );
}
