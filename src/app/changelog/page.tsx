import type { Metadata } from 'next';
import type { ReactNode } from 'react';
import { PageShell } from '@/components/site-chrome';
import { Code, CodeBlock } from '@/components/prose';
import {
  GITHUB_RELEASES_URL,
  fetchReleases,
  type Release,
} from '@/lib/releases';

export const metadata: Metadata = {
  title: 'Mux-NF Changelog',
  description:
    'Every Mux-NF release published on GitHub: version tags, release dates, and per-commit change notes for the Nerd Font manager.',
  alternates: { canonical: '/changelog' },
  openGraph: {
    type: 'article',
    url: '/changelog',
    siteName: 'Mux-NF',
    title: 'Mux-NF Changelog',
    description:
      'Every Mux-NF release published on GitHub: version tags, release dates, and per-commit change notes.',
  },
};

const INLINE_RE =
  /\[([^\]]+)\]\((https?:[^)\s]+)\)|`([^`]+)`|\*\*([^*]+)\*\*|_([^_]+)_/g;

function renderInline(text: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(INLINE_RE)) {
    if (m.index > last) nodes.push(text.slice(last, m.index));
    const [full, linkText, url, code, bold, italic] = m;
    if (url) {
      nodes.push(
        <a
          key={m.index}
          href={url}
          target="_blank"
          rel="noreferrer"
          className="break-all rounded-sm text-tn-blue outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring"
        >
          {linkText}
          <span className="sr-only"> (opens in new tab)</span>
        </a>
      );
    } else if (code !== undefined) {
      nodes.push(<Code key={m.index}>{code}</Code>);
    } else if (bold !== undefined) {
      nodes.push(
        <strong key={m.index} className="font-semibold text-foreground">
          {bold}
        </strong>
      );
    } else if (italic !== undefined) {
      nodes.push(<em key={m.index}>{italic}</em>);
    } else {
      nodes.push(full);
    }
    last = m.index + full.length;
  }
  if (last < text.length) nodes.push(text.slice(last));
  return nodes;
}

// Release bodies repeat the release name as their first heading; skip that
// one and render the rest (notes line, bullet lists, code fences).
function ReleaseBody({ body }: { body: string }) {
  const blocks: ReactNode[] = [];
  const lines = body.split('\n');
  let list: string[] = [];
  let seenHeading = false;

  const flushList = () => {
    if (!list.length) return;
    const items = list;
    list = [];
    blocks.push(
      <ul key={`ul-${blocks.length}`} className="list-disc space-y-2 pl-5">
        {items.map((item, i) => (
          <li key={i}>{renderInline(item)}</li>
        ))}
      </ul>
    );
  };

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i].trim();
    if (line.startsWith('```')) {
      flushList();
      const code: string[] = [];
      while (++i < lines.length && !lines[i].trim().startsWith('```')) {
        code.push(lines[i]);
      }
      blocks.push(
        <CodeBlock key={`pre-${blocks.length}`}>{code.join('\n')}</CodeBlock>
      );
      continue;
    }
    if (line.startsWith('- ') || line.startsWith('* ')) {
      list.push(line.slice(2));
      continue;
    }
    flushList();
    if (!line) continue;
    if (line.startsWith('## ')) {
      if (!seenHeading) {
        seenHeading = true;
        continue;
      }
      blocks.push(
        <h3
          key={`h-${blocks.length}`}
          className="text-lg font-bold text-foreground"
        >
          {renderInline(line.slice(3))}
        </h3>
      );
      continue;
    }
    if (line.startsWith('### ')) {
      blocks.push(
        <h4
          key={`h-${blocks.length}`}
          className="text-base font-semibold text-foreground"
        >
          {renderInline(line.slice(4))}
        </h4>
      );
      continue;
    }
    blocks.push(<p key={`p-${blocks.length}`}>{renderInline(line)}</p>);
  }
  flushList();

  return <div className="mt-4 space-y-4">{blocks}</div>;
}

const dateFmt = new Intl.DateTimeFormat('en-GB', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
});

function ReleaseArticle({ release }: { release: Release }) {
  const date = new Date(release.publishedAt);
  return (
    <article>
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-2">
        <h2 className="text-xl font-bold text-balance text-foreground sm:text-2xl">
          {release.name}
        </h2>
        {release.prerelease ? (
          <span className="rounded-full border border-tn-yellow/40 px-2 py-0.5 font-mono text-xs text-tn-yellow">
            Pre-release
          </span>
        ) : null}
      </div>
      <p className="mt-2 font-mono text-xs text-tn-comment">
        <Code>{release.tag}</Code>
        {' · '}
        <time dateTime={release.publishedAt}>
          {Number.isNaN(date.getTime())
            ? release.publishedAt
            : dateFmt.format(date)}
        </time>
        {' · '}
        <a
          href={release.url}
          target="_blank"
          rel="noreferrer"
          className="rounded-sm text-tn-blue outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring"
        >
          View on GitHub<span className="sr-only"> (opens in new tab)</span>
        </a>
      </p>
      <div className="text-sm leading-relaxed text-muted-foreground sm:text-base">
        <ReleaseBody body={release.body} />
      </div>
    </article>
  );
}

export default async function ChangelogPage() {
  const releases = await fetchReleases();

  return (
    <PageShell>
      <p className="mb-3 font-mono text-xs tracking-widest text-tn-cyan uppercase">
        Changelog
      </p>
      <h1 className="text-3xl font-extrabold tracking-tight text-balance sm:text-4xl lg:text-5xl">
        Mux-NF releases
      </h1>
      <p className="mt-4 max-w-2xl text-base leading-relaxed text-muted-foreground text-pretty sm:text-lg">
        Every version published on{' '}
        <a
          href={GITHUB_RELEASES_URL}
          target="_blank"
          rel="noreferrer"
          className="rounded-sm text-tn-blue outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring"
        >
          GitHub<span className="sr-only"> (opens in new tab)</span>
        </a>
        , newest first, with the commits that went into each release.
      </p>

      {releases.length ? (
        <div className="mt-12 flex flex-col gap-12">
          {releases.map((r) => (
            <ReleaseArticle key={r.tag} release={r} />
          ))}
        </div>
      ) : (
        <p className="mt-12 text-sm leading-relaxed text-muted-foreground sm:text-base">
          The release list could not be loaded right now. Read it on{' '}
          <a
            href={GITHUB_RELEASES_URL}
            target="_blank"
            rel="noreferrer"
            className="rounded-sm text-tn-blue outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring"
          >
            GitHub Releases<span className="sr-only"> (opens in new tab)</span>
          </a>{' '}
          instead.
        </p>
      )}
    </PageShell>
  );
}
