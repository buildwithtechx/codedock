import type { ReactNode } from 'react';

interface Props {
  children: ReactNode;
  active?: boolean;
  className?: string;
}

export function Pill({ children, active = false, className = '' }: Props) {
  return (
    <span
      className={`inline-flex h-7 items-center rounded-full px-[11px] text-[13px] whitespace-nowrap ring-1 ring-white/5 ring-inset ${active ? 'text-snow bg-white/9' : 'text-fog bg-white/3'} ${className}`}
    >
      {children}
    </span>
  );
}
