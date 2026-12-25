import type { ReactNode } from 'react';

interface Props {
  children: ReactNode;
  className?: string;
}

export function WindowFrame({ children, className = '' }: Props) {
  return (
    <div
      className={`bg-panel text-mist overflow-hidden rounded-xl text-sm ring-1 ring-white/8 ring-inset ${className}`}
    >
      {children}
    </div>
  );
}
