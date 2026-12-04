import type { ReactNode } from 'react';

import { Card } from '@/components/ui/card';

export function CliDemoContainer({ children }: { children: ReactNode }) {
  return (
    <Card aria-label="CLI demo" className="min-w-0 p-4">
      {children}
    </Card>
  );
}
