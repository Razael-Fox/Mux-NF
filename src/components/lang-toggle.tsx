'use client';

import { Globe } from 'reicon-react';
import type { Lang } from '@/lib/i18n';

export function LangToggle({
  lang,
  onChange,
}: {
  lang: Lang;
  onChange: (lang: Lang) => void;
}) {
  const target = lang === 'en' ? 'Indonesian' : 'English';
  return (
    <button
      type="button"
      onClick={() => onChange(lang === 'en' ? 'id' : 'en')}
      aria-label={`${lang === 'en' ? 'English' : 'Indonesian'} (${lang.toUpperCase()}). Switch to ${target}`}
      className="flex h-11 w-full items-center gap-3 rounded-lg px-3 text-base font-medium text-foreground outline-none transition-colors hover:bg-white/5 focus-visible:ring-3 focus-visible:ring-ring"
    >
      <Globe size={20} aria-hidden="true" className="shrink-0" />
      {lang.toUpperCase()}
    </button>
  );
}
