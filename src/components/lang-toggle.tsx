"use client";

import { Globe } from 'reicon-react';
import { Button } from '@/components/ui/button';
import type { Lang } from '@/lib/i18n';

export function LangToggle({ lang, onChange }: { lang: Lang; onChange: (lang: Lang) => void }) {
  const target = lang === 'en' ? 'Indonesian' : 'English';
  return (
    <Button
      variant="ghost"
      onClick={() => onChange(lang === 'en' ? 'id' : 'en')}
      className="flex items-center gap-1.5 h-11 px-3"
      aria-label={`${lang === 'en' ? 'English' : 'Indonesian'} (${lang.toUpperCase()}). Switch to ${target}`}
    >
      <Globe size={16} aria-hidden="true" />
      <span className="uppercase font-bold" aria-hidden="true">{lang}</span>
    </Button>
  );
}
