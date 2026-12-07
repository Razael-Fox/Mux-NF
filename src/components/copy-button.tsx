"use client";

import { useState } from 'react';
import { Check, Copy } from 'reicon-react';
import { Button } from '@/components/ui/button';

type State = 'idle' | 'copied' | 'failed';

export function CopyButton({
  command,
  label,
  copiedLabel,
  failedLabel,
  failedShortLabel,
}: {
  command: string;
  label: string;
  copiedLabel: string;
  failedLabel: string;
  failedShortLabel: string;
}) {
  const [state, setState] = useState<State>('idle');

  async function copy() {
    try {
      await navigator.clipboard.writeText(command);
      setState('copied');
    } catch {
      setState('failed');
    }
    setTimeout(() => setState('idle'), 2500);
  }

  return (
    <>
      <Button
        variant="secondary"
        onClick={copy}
        className="w-full sm:w-auto font-sans shrink-0 h-11"
      >
        {state === 'copied' ? (
          <Check size={16} aria-hidden="true" />
        ) : (
          <Copy size={16} aria-hidden="true" />
        )}
        {state === 'copied' ? copiedLabel : state === 'failed' ? failedShortLabel : label}
      </Button>
      <span role="status" className="sr-only">
        {state === 'copied' ? copiedLabel : state === 'failed' ? failedLabel : ''}
      </span>
    </>
  );
}
