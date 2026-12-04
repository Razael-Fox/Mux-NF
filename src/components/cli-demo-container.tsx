import type { ReactNode } from 'react';

import { Card } from '@/components/ui/card';

export function CliDemoContainer({ children }: { children: ReactNode }) {
  return (
    <Card
      role="group"
      aria-label="CLI demo"
      className="min-w-0 gap-4 overflow-hidden rounded-xl border border-[#292e42] bg-[#16161e] p-4 shadow-none sm:p-5"
    >
      {children}
    </Card>
  );
}
