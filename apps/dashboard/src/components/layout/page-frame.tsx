import type * as React from 'react';
import { cn } from '#/lib/utils';
import { useAiSidebarStore } from '#/stores/ai-sidebar-store';
import { ContextRail } from './context-rail';

type PageFrameProps = {
  children: React.ReactNode;
  rail?: React.ReactNode;
  railPosition?: 'left' | 'right';
  className?: string;
  mainClassName?: string;
  hideRailWhenStacked?: boolean;
};

export function PageFrame({
  children,
  rail,
  railPosition = 'right',
  className,
  mainClassName,
  hideRailWhenStacked = false,
}: PageFrameProps) {
  const aiSidebarOpen = useAiSidebarStore((s) => s.isOpen);

  if (!rail) {
    return <div className={cn('min-w-0', className)}>{children}</div>;
  }

  const isLeft = railPosition === 'left';
  const gridCols = isLeft
    ? aiSidebarOpen
      ? '2xl:grid-cols-[220px_minmax(0,1fr)]'
      : 'lg:grid-cols-[220px_minmax(0,1fr)]'
    : aiSidebarOpen
      ? '2xl:grid-cols-[minmax(0,1fr)_280px]'
      : 'lg:grid-cols-[minmax(0,1fr)_21.25rem]';

  return (
    <div className={cn('grid min-w-0 grid-cols-1 items-start gap-6', gridCols, className)}>
      {isLeft && <ContextRail hideWhenStacked={hideRailWhenStacked}>{rail}</ContextRail>}
      <section className={cn('min-w-0', mainClassName)}>{children}</section>
      {!isLeft && <ContextRail hideWhenStacked={hideRailWhenStacked}>{rail}</ContextRail>}
    </div>
  );
}
