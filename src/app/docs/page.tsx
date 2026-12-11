import type { Metadata } from 'next';
import Link from 'next/link';
import { PageShell } from '@/components/site-chrome';
import {
  Code,
  CodeBlock,
  FooterLinks,
  ProseLink,
  SectionTitle,
} from '@/components/prose';
import { GITHUB_URL, SITE_URL } from '@/lib/site';

const title = 'Build Mux-NF from source';
const description =
  'Requirements, clone, build, cross-compile, and Termux notes for compiling the Mux-NF Nerd Font manager from source with Go.';

export const metadata: Metadata = {
  title,
  description,
  alternates: { canonical: '/docs' },
  openGraph: {
    type: 'article',
    url: '/docs',
    siteName: 'Mux-NF',
    title,
    description,
  },
};

export default function DocsPage() {
  return (
    <PageShell>
      <p className="mb-3 font-mono text-xs uppercase tracking-widest text-tn-cyan">
        Documentation
      </p>
      <h1 className="text-3xl font-extrabold tracking-tight text-balance sm:text-4xl lg:text-5xl">
        Build Mux-NF from source
      </h1>
      <p className="mt-4 max-w-2xl text-base leading-relaxed text-muted-foreground text-pretty sm:text-lg">
        The <ProseLink href="/#installation">one-line installer</ProseLink>{' '}
        downloads a prebuilt binary and needs no toolchain. Build from source
        when you want to compile it yourself, cross-compile for another
        platform, or work on the code.
      </p>

      <section className="mt-12">
        <SectionTitle>Requirements</SectionTitle>
        <ul className="list-disc space-y-2 pl-5 text-sm leading-relaxed text-muted-foreground sm:text-base">
          <li>
            <strong className="text-foreground">Go 1.27 or newer</strong> on
            your <Code>PATH</Code>.
          </li>
          <li>
            <strong className="text-foreground">git</strong> to clone the
            repository.
          </li>
          <li>
            On Termux, a{' '}
            <strong className="text-foreground">C toolchain</strong> (cgo) is
            required for DNS resolution. Install clang with{' '}
            <Code>pkg install clang</Code>.
          </li>
          <li>A terminal with 256-color support to run the TUI.</li>
        </ul>
      </section>

      <section className="mt-10">
        <SectionTitle>Clone and build</SectionTitle>
        <CodeBlock>{`git clone https://github.com/Razael-Fox/Mux-NF.git
cd Mux-NF
go build -trimpath -ldflags="-s -w" -o mux-nf .`}</CodeBlock>
        <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          Then move the binary somewhere on your <Code>PATH</Code>, for example{' '}
          <Code>~/bin</Code> or <Code>$PREFIX/bin</Code> on Termux, and run it:
        </p>
        <CodeBlock>{`mkdir -p ~/bin
mv mux-nf ~/bin/
mux-nf`}</CodeBlock>
      </section>

      <section className="mt-10">
        <SectionTitle>Cross-compilation</SectionTitle>
        <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          The project builds without cgo, so <Code>CGO_ENABLED=0</Code> produces
          static binaries for desktop targets:
        </p>
        <CodeBlock>{`CGO_ENABLED=0 GOOS=linux  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-arm64 .
CGO_ENABLED=0 GOOS=linux  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-amd64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-amd64 .`}</CodeBlock>
        <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
          On Termux, build natively with cgo enabled (the default) instead of
          cross-compiling. Android has no <Code>/etc/resolv.conf</Code>, so a
          pure-Go DNS resolver built with <Code>CGO_ENABLED=0</Code> reports the
          app as offline even with working Wi-Fi.
        </p>
      </section>

      <section className="mt-10">
        <SectionTitle>Run the tests</SectionTitle>
        <CodeBlock>{`go test ./...
go vet ./...`}</CodeBlock>
      </section>

      <Link
        href="/docs/headless"
        className="mt-10 block rounded-xl border border-white/10 bg-black/50 p-5 transition-colors outline-none hover:border-tn-cyan/40 focus-visible:ring-3 focus-visible:ring-ring"
      >
        <span className="font-mono text-xs uppercase tracking-widest text-tn-cyan">
          Headless CLI
        </span>
        <span className="mt-1 block text-base font-semibold text-foreground">
          Script font installs, backups, and imports
        </span>
        <span className="mt-1 block text-sm leading-relaxed text-muted-foreground">
          Run Mux-NF non-interactively with JSON output, documented exit codes,
          and backup/restore commands.
        </span>
      </Link>

      <FooterLinks>
        <ProseLink
          external
          href={`${GITHUB_URL}#readme`}
          className="text-sm font-semibold"
        >
          Read the full README on GitHub
        </ProseLink>
        <ProseLink
          external
          href={`${SITE_URL}/install`}
          tone="text-tn-purple"
          className="text-sm font-semibold"
        >
          Use the installer instead
        </ProseLink>
      </FooterLinks>
    </PageShell>
  );
}
