import type { ReactNode } from 'react';
import { Reveal } from './reveal';

interface Props {
  children: ReactNode;
  className: string;
}

export function StatementPair({ children, className }: Props) {
  return (
    <div className="mx-auto max-w-[1392px] px-4 md:px-6">
      <Reveal>
        <div className={`grid gap-2 rounded-xl p-3 ring-1 ring-white/6 ring-inset ${className}`}>
          {children}
        </div>
      </Reveal>
    </div>
  );
}
