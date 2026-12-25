import type { ReactNode } from 'react';

interface Props {
  title: string;
  description: string;
  label?: ReactNode;
  align?: 'start' | 'center';
  children?: ReactNode;
}

const alignments = {
  start: { header: '', actions: '' },
  center: { header: 'text-center', actions: 'justify-center' },
};

export function PageHero({ title, description, label, align = 'start', children }: Props) {
  const { header, actions } = alignments[align];
  const centered = align === 'center' ? 'mx-auto' : '';
  return (
    <header className={`px-2 pt-16 pb-14 md:px-8 md:pt-[clamp(80px,9vw,128px)] md:pb-20 ${header}`}>
      {label && <div className="animate-rise text-fog mb-4 text-[13px]">{label}</div>}
      <h1
        className={`animate-rise text-snow max-w-[760px] text-[clamp(36px,4vw,48px)] leading-[1.04] font-[590] tracking-[-0.6px] text-balance ${centered}`}
      >
        {title}
      </h1>
      <p
        className={`animate-rise text-fog mt-5 max-w-[600px] text-[17px] leading-7 text-pretty [animation-delay:100ms] ${centered}`}
      >
        {description}
      </p>
      {children && (
        <div
          className={`animate-rise mt-8 flex flex-wrap items-center gap-3 [animation-delay:200ms] ${actions}`}
        >
          {children}
        </div>
      )}
    </header>
  );
}
