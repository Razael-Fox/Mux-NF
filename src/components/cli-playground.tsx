"use client";

import { useState } from 'react';
import { REAL_INSTALL } from '@/lib/transcripts';
import { VERSION } from '@/lib/site';

// Real TUI strings from `mux-nf` v2.0.0 (termux/arm64). Interactive web recreation —
// NOT the native binary; no fonts are downloaded/installed here.
const MENU = [
  'Install New Fonts',
  'Switch Active Font',
  'View Logs',
  'Backup Profile',
  'Restore Profile',
  'Clear Cache',
  'Exit',
];
// Sample of Nerd Font names; the real app fetches the live list from GitHub releases.
const FONTS = [
  'FiraCode', 'JetBrainsMono', 'Meslo', 'Hack', 'CascadiaCode', 'FiraMono',
  'SourceCodePro', 'UbuntuMono', 'RobotoMono', 'Inconsolata', 'Iosevka',
  'MapleMono', 'SpaceMono', 'VictorMono', 'Gohu',
];

type Screen = 'menu' | 'fonts' | 'done';

export function CliPlayground() {
  const [screen, setScreen] = useState<Screen>('menu');
  const [cursor, setCursor] = useState(0);
  const [query, setQuery] = useState('');
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const [note, setNote] = useState('');

  const list = screen === 'fonts'
    ? FONTS.filter((f) => f.toLowerCase().includes(query.toLowerCase()))
    : MENU;

  function choose(idx: number) {
    if (screen === 'menu') {
      const item = MENU[idx];
      if (item === 'Exit') { setNote('Ctrl+C quits.'); return; }
      if (item === 'Install New Fonts') { setScreen('fonts'); setCursor(0); setQuery(''); setSelected(new Set()); }
      else { setNote(`${item} — no-op in this web recreation.`); }
      return;
    }
    // fonts screen: Enter confirms selection
    const picks = selected.size ? [...selected] : [list[idx]].filter(Boolean);
    // recreation only: show real captured transcript; no real download
    setScreen('done');
    setNote(`selected: ${picks.join(', ')}`);
  }

  function onKeyDown(e: React.KeyboardEvent<HTMLDivElement>) {
    const n = list.length || 1;
    if (e.key === 'ArrowDown' || e.key === 'j') { e.preventDefault(); setCursor((c) => (c + 1) % n); return; }
    if (e.key === 'ArrowUp' || e.key === 'k') { e.preventDefault(); setCursor((c) => (c - 1 + n) % n); return; }
    if (e.key === 'Escape') { e.preventDefault(); setScreen('menu'); setCursor(0); setQuery(''); setSelected(new Set()); setNote(''); return; }
    if (e.key === 'Enter') { e.preventDefault(); choose(cursor); return; }
    if (screen === 'fonts') {
      if (e.key === ' ') { // Space toggles selection
        e.preventDefault();
        const f = list[cursor];
        if (f) setSelected((s) => { const x = new Set(s); if (x.has(f)) { x.delete(f); } else { x.add(f); } return x; });
        return;
      }
      if (e.key === 'Backspace') { e.preventDefault(); setQuery((q) => q.slice(0, -1)); setCursor(0); return; }
      if (e.key.length === 1 && !e.metaKey && !e.ctrlKey && !e.altKey) { // type to search
        e.preventDefault(); setQuery((q) => q + e.key); setCursor(0); return;
      }
    }
  }

  const header = (
    <div className="flex items-center justify-between gap-4 border-b border-[#292e42] pb-2 mb-3">
      <span className="truncate"><span className="nf" aria-hidden="true">{'\uF17B'}</span> <span className="font-bold">Mux-NF</span> <span className="text-[#9ece6a]">v{VERSION}</span></span>
      <span className="whitespace-nowrap"><span className="text-[#565f89]">Termux</span> │ <span className="text-[#9ece6a]">online</span></span>
    </div>
  );

  return (
    <div
      role="application"
      aria-label="Interactive recreation of the Mux-NF terminal UI. Click to focus; use arrow keys or j/k, Enter, Space, Esc, and type to search. Simulated — no real fonts are downloaded."
      tabIndex={0}
      onKeyDown={onKeyDown}
      className="rounded-md border border-[#292e42] p-3 sm:p-4 min-w-0 font-mono text-[11px] sm:text-sm leading-relaxed outline-none focus-visible:ring-2 focus-visible:ring-[#7aa2f7]"
    >
      {header}
      <p className="text-[#565f89] mb-2" aria-live="polite">
        web recreation · not the real binary · no fonts installed · {note || 'focus + ↑↓/Enter'}
      </p>

      {screen === 'menu' && (
        <>
          <p className="font-bold mb-2">Main Menu</p>
          {MENU.map((m, i) => (
            <p key={m} className={i === cursor ? 'text-[#7dcfff] font-bold' : 'text-foreground'}>
              {i === cursor ? '❯  ' : '   '}{m}
            </p>
          ))}
          <p className="text-[#565f89] mt-3">[↑↓] Navigate  •  [Enter] Select</p>
        </>
      )}

      {screen === 'fonts' && (
        <>
          <p className="font-bold mb-1">Install New Fonts</p>
          <p className="text-[#565f89] mb-2" aria-label="search">/ {query || 'type to search…'}</p>
          <div className="max-h-48 overflow-y-auto">
            {list.length === 0 && <p className="text-[#565f89]">no matches</p>}
            {list.map((f, i) => (
              <p key={f} className={i === cursor ? 'text-[#7dcfff] font-bold' : 'text-foreground'}>
                {i === cursor ? '❯ ' : '  '}{selected.has(f) ? '[x]' : '[ ]'} {f}
              </p>
            ))}
          </div>
          <p className="text-[#565f89] mt-3">[Space] toggle  •  [Enter] install  •  [Esc] back · selected: {selected.size}</p>
          <p className="text-[10px] text-[#565f89] mt-1">sample list; real app fetches live Nerd Fonts from GitHub</p>
        </>
      )}

      {screen === 'done' && (
        <pre className="whitespace-pre-wrap text-[#9ece6a] mt-1" aria-label="real captured mux-nf output">{REAL_INSTALL}</pre>
      )}
    </div>
  );
}
