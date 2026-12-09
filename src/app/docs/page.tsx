import type { Metadata } from 'next';
import Link from 'next/link';
import { SiteFooter, SiteHeader } from '@/components/site-chrome';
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

export default function DocsPage() {
  return (
    <div className="relative flex min-h-dvh flex-col overflow-x-hidden bg-background font-sans text-foreground">
      <SiteHeader />

      <main
        lang="en"
        className="page-enter relative z-10 mx-auto w-full max-w-3xl flex-1 px-4 pt-24 pb-12 sm:px-6 sm:pt-32 sm:pb-16"
      >
        <p className="mb-3 font-mono text-xs uppercase tracking-widest text-tn-cyan">
          Documentation
        </p>
        <h1 className="text-3xl font-extrabold tracking-tight text-balance sm:text-4xl lg:text-5xl">
          Build Mux-NF from source
        </h1>
        <p className="mt-4 max-w-2xl text-base leading-relaxed text-muted-foreground text-pretty sm:text-lg">
          The{' '}
          <Link href="/#installation" className="text-tn-blue hover:underline">
            one-line installer
          </Link>{' '}
          downloads a prebuilt binary and needs no toolchain. Build from source
          when you want to compile it yourself, cross-compile for another
          platform, or work on the code.
        </p>

        <section className="mt-12">
          <SectionTitle>Requirements</SectionTitle>
          <ul className="list-disc space-y-2 pl-5 text-sm leading-relaxed text-muted-foreground sm:text-base">
            <li>
              <strong className="text-foreground">Go 1.27 or newer</strong> on
              your <code className="font-mono text-tn-cyan">PATH</code>.
            </li>
            <li>
              <strong className="text-foreground">git</strong> to clone the
              repository.
            </li>
            <li>
              On Termux, a{' '}
              <strong className="text-foreground">C toolchain</strong> (cgo) is
              required for DNS resolution. Install clang with{' '}
              <code className="font-mono text-tn-cyan">pkg install clang</code>.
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
            Then move the binary somewhere on your{' '}
            <code className="font-mono text-tn-cyan">PATH</code>, for example{' '}
            <code className="font-mono text-tn-cyan">~/bin</code> or{' '}
            <code className="font-mono text-tn-cyan">$PREFIX/bin</code> on
            Termux, and run it:
          </p>
          <CodeBlock>{`mkdir -p ~/bin
mv mux-nf ~/bin/
mux-nf`}</CodeBlock>
        </section>

        <section className="mt-10">
          <SectionTitle>Cross-compilation</SectionTitle>
          <p className="mb-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            The project builds without cgo, so{' '}
            <code className="font-mono text-tn-cyan">CGO_ENABLED=0</code>{' '}
            produces static binaries for desktop targets:
          </p>
          <CodeBlock>{`CGO_ENABLED=0 GOOS=linux  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-arm64 .
CGO_ENABLED=0 GOOS=linux  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-linux-amd64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/mux-nf-darwin-amd64 .`}</CodeBlock>
          <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
            On Termux, build natively with cgo enabled (the default) instead of
            cross-compiling. Android has no{' '}
            <code className="font-mono text-tn-cyan">/etc/resolv.conf</code>, so
            a pure-Go DNS resolver built with{' '}
            <code className="font-mono text-tn-cyan">CGO_ENABLED=0</code>{' '}
            reports the app as offline even with working Wi-Fi.
          </p>
        </section>

        <section className="mt-10">
          <SectionTitle>Run the tests</SectionTitle>
          <CodeBlock>{`go test ./...
go vet ./...`}</CodeBlock>
        </section>

        <Link
          href="/docs/headless"
          className="mt-10 block rounded-xl border border-white/10 bg-black/50 p-5 transition-colors hover:border-tn-cyan/40"
        >
          <span className="font-mono text-xs uppercase tracking-widest text-tn-cyan">
            Headless CLI
          </span>
          <span className="mt-1 block text-base font-semibold text-foreground">
            Script font installs, backups, and imports
          </span>
          <span className="mt-1 block text-sm leading-relaxed text-muted-foreground">
            Run Mux-NF non-interactively with JSON output, documented exit
            codes, and backup/restore commands.
          </span>
        </Link>

        <div className="mt-12 flex flex-wrap gap-4 border-t border-white/5 pt-8">
          <a
            href={`${GITHUB_URL}#readme`}
            className="text-sm font-semibold text-tn-blue hover:underline"
          >
            Read the full README on GitHub
          </a>
          <a
            href={`${SITE_URL}/install`}
            className="text-sm font-semibold text-tn-purple hover:underline"
          >
            Use the installer instead
          </a>
        </div>
      </main>

      <SiteFooter lang="en" />
    </div>
  );
}
