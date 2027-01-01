'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import type { ComponentProps } from 'react';
import { BASE_PATH, isPrefixedPath, withBase } from '@/lib/site';

type BaseLinkProps = Omit<ComponentProps<typeof Link>, 'href'> & {
  href: string;
};

/** Internal link that keeps the current base (/ or /t/mux-nf). */
export function BaseLink({ href, ...props }: BaseLinkProps) {
  const pathname = usePathname() || '/';
  const base = isPrefixedPath(pathname) ? BASE_PATH : '';
  return <Link href={withBase(href, base)} {...props} />;
}
