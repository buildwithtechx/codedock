import type { ReactNode } from 'react';
import { Reveal } from './reveal';

interface Props {
  children: ReactNode;
  className: string;
}

export function FeatureGrid({ children, className }: Props) {
  return (
    <Reveal delay={120}>
      <div
        className={`grid gap-px overflow-hidden rounded-lg border border-white/8 bg-white/8 ${className}`}
      >
        {children}
      </div>
    </Reveal>
  );
}
