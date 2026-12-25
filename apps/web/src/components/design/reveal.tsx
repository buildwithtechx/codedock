import type { CSSProperties, ReactNode } from 'react';
import { useInView } from '#/hooks/use-in-view';

interface Props {
  children: ReactNode;
  className?: string;
  delay?: number;
  as?: 'div' | 'span';
}

export function Reveal({ children, className = '', delay = 0, as: Element = 'div' }: Props) {
  const [ref, visible] = useInView<HTMLDivElement & HTMLSpanElement>({ once: true });
  return (
    <Element
      ref={ref}
      data-visible={visible}
      className={`reveal ${className}`}
      style={{ '--reveal-delay': `${delay}ms` } as CSSProperties}
    >
      {children}
    </Element>
  );
}
