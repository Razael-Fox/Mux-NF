"use client";

import { Copy } from 'reicon-react';
import { Button } from '@/components/ui/button';

export function CopyButton({ command, label }: { command: string; label: string }) {
  return (
    <Button
      variant="secondary"
      onClick={() => navigator.clipboard.writeText(command)}
      className="w-full sm:w-auto font-sans shrink-0 h-11"
    >
      <Copy size={16} aria-hidden="true" /> {label}
    </Button>
  );
}
