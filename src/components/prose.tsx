import type { ReactNode } from 'react';
import { BaseLink } from '@/components/base-link';
import { cn } from 'cn';
import { tokenizeShell, type TokenKind } from '@/lib/highlight';

// Tokyo Night roles for shell tokens (see lib/highlight.ts).
const tokenClass: Record<TokenKind, string> = {
  plain: '',
  command: 'text-tn-blue',
  flag: 'text-tn-purple',
  string: 'text-tn-green',
  comment: 'text-tn-comment italic',
  variable: 'text-tn-orange',
  number: 'text-tn-orange',
  operator: 'text-tn-cyan',
  keyword: 'text-tn-purple',
  env: 'text-tn-orange',
};

/** Shell snippet with Tokyo Night token colors. */
export function ShellCode({ code }: { code: string }) {
  return (
    <>
      {tokenizeShell(code).map((tok, i) =>
        tok.kind === 'plain' ? (
          tok.text
        ) : (
          <span key={i} className={tokenClass[tok.kind]}>
            {tok.text}
          </span>
        )
      )}
    </>
  );
}

export function CodeBlock({ children }: { children: string }) {
  return (
    <pre className="overflow-x-auto overscroll-x-contain rounded-xl border border-white/10 bg-black/50 p-4 font-mono text-xs leading-relaxed text-foreground sm:text-sm">
      <code translate="no">
        <ShellCode code={children} />
      </code>
    </pre>
  );
}

export function SectionTitle({ children }: { children: ReactNode }) {
  return (
    <h2 className="mb-3 text-xl font-bold text-foreground sm:text-2xl">
      {children}
    </h2>
  );
}

export function Code({ children }: { children: ReactNode }) {
  return <code className="font-mono text-tn-cyan">{children}</code>;
}

const linkClass =
  'rounded-sm outline-none focus-visible:ring-3 focus-visible:ring-ring focus-visible:ring-offset-0';

/**
 * Closing link row for docs pages. One shared layout so every docs page
 * wraps identically: stacked at the leading edge on narrow viewports,
 * a single row once there is room — never dependent on label lengths.
 */
export function FooterLinks({ children }: { children: ReactNode }) {
  return (
    <div className="mt-12 flex flex-col items-start gap-3 border-t border-white/5 pt-8 sm:flex-row sm:flex-wrap sm:items-center sm:gap-4">
      {children}
    </div>
  );
}

/** Inline prose link. External links open in a new tab and say so to AT. */
export function ProseLink({
  href,
  external = false,
  className,
  tone = 'text-tn-blue',
  children,
}: {
  href: string;
  external?: boolean;
  className?: string;
  tone?: string;
  children: ReactNode;
}) {
  const cls = cn(linkClass, tone, 'hover:underline', className);
  const suffix = external ? (
    <span className="sr-only"> (opens in new tab)</span>
  ) : null;
  if (external) {
    return (
      <a href={href} target="_blank" rel="noreferrer" className={cls}>
        {children}
        {suffix}
      </a>
    );
  }
  return (
    <BaseLink href={href} className={cls}>
      {children}
      {suffix}
    </BaseLink>
  );
}
