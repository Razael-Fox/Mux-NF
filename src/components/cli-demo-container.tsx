import type { ReactNode } from 'react';

import { Card } from '@/components/ui/card';

export function CliDemoContainer({ children }: { children: ReactNode }) {
  return (
    <Card
      role="group"
      aria-label="Mux-NF terminal screenshots"
      className="min-w-0 gap-4 overflow-hidden rounded-xl border border-border bg-card p-4 shadow-none sm:p-5"
    >
      {children}
    </Card>
  );
}
