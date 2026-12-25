import type { ReactNode } from 'react';

interface Props {
  children: ReactNode;
  className?: string;
}

export function ArtWindow({ children, className = '' }: Props) {
  return (
    <div
      className={`bg-panel ease-glide absolute top-9 left-5 overflow-hidden rounded-xl text-sm ring-1 ring-white/7 transition-transform duration-700 ring-inset group-hover/cell:-translate-y-1.5 md:left-[58px] ${className}`}
    >
      {children}
    </div>
  );
}
