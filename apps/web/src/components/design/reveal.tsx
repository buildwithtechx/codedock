import type { CSSProperties, ReactNode } from 'react';
import { useInView } from '#/hooks/use-in-view';

interface Props {
  children: ReactNode;
  className?: string;
  delay?: number;
}

export function Reveal({ children, className = '', delay = 0 }: Props) {
  const [ref, visible] = useInView<HTMLDivElement>({ once: true });
  return (
    <div
      ref={ref}
      data-visible={visible}
      className={`reveal ${className}`}
      style={{ '--reveal-delay': `${delay}ms` } as CSSProperties}
    >
      {children}
    </div>
  );
}
