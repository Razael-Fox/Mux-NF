import type { ReactNode } from 'react';

export const navItemClass =
  'group/nav flex h-11 items-center justify-center rounded-lg px-3 outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring';

export const navIconClass =
  'shrink-0 transition-transform duration-150 ease-out group-hover/nav:-translate-x-0.5 group-focus-within/nav:-translate-x-0.5 group-active/nav:-translate-x-0.5 motion-reduce:transition-none';

export function NavLabel({ children }: { children: ReactNode }) {
  return (
    <span
      aria-hidden="true"
      className="grid grid-cols-[0fr] overflow-hidden opacity-0 transition-[grid-template-columns,opacity] duration-200 ease-out group-hover/nav:grid-cols-[1fr] group-hover/nav:opacity-100 group-focus-within/nav:grid-cols-[1fr] group-focus-within/nav:opacity-100 group-active/nav:grid-cols-[1fr] group-active/nav:opacity-100 motion-reduce:transition-none"
    >
      <span className="min-w-0 overflow-hidden">
        <span className="block -translate-x-1 translate-y-1 pl-2 text-xs font-medium whitespace-nowrap transition-transform duration-200 ease-out group-hover/nav:translate-x-0 group-hover/nav:translate-y-0 group-focus-within/nav:translate-x-0 group-focus-within/nav:translate-y-0 group-active/nav:translate-x-0 group-active/nav:translate-y-0 motion-reduce:transition-none">
          {children}
        </span>
      </span>
    </span>
  );
}
