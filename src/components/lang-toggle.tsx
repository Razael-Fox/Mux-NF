'use client';

import { Globe } from 'reicon-react';
import { Button } from '@/components/ui/button';
import { NavLabel, navIconClass, navItemClass } from '@/components/nav-pill';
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
    <Button
      variant="ghost"
      onClick={() => onChange(lang === 'en' ? 'id' : 'en')}
      className={navItemClass}
      aria-label={`${lang === 'en' ? 'English' : 'Indonesian'} (${lang.toUpperCase()}). Switch to ${target}`}
    >
      <Globe size={18} aria-hidden="true" className={navIconClass} />
      <NavLabel>{lang.toUpperCase()}</NavLabel>
    </Button>
  );
}
