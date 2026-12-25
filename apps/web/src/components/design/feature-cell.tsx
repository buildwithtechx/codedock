import type { ReactNode } from 'react';
import { type SiteHref, SiteLink } from '#/components/site-link';

interface Props {
  title: string;
  detail: string;
  children: ReactNode;
  href?: SiteHref;
  size?: 'small' | 'medium' | 'large';
  bleeds?: boolean;
}

const heights = {
  small: 'min-h-[400px] md:min-h-[440px]',
  medium: 'min-h-[420px] md:min-h-[560px]',
  large: 'min-h-[460px] md:min-h-[640px]',
};

export function FeatureCell({
  title,
  detail,
  children,
  href,
  size = 'small',
  bleeds = false,
}: Props) {
  return (
    <article
      className={`group/cell bg-night relative flex flex-col overflow-hidden ${heights[size]}`}
    >
      <div className="pointer-events-none relative z-10 min-h-0 flex-1 overflow-hidden">
        {children}
        <div
          aria-hidden="true"
          className="from-night absolute inset-0 z-40 bg-linear-to-t from-3% to-transparent to-40%"
        />
        {bleeds && (
          <div
            aria-hidden="true"
            className="from-night/90 absolute inset-y-0 right-0 z-40 w-2/5 bg-linear-to-l to-transparent transition-opacity duration-500 group-hover/cell:opacity-50"
          />
        )}
      </div>
      <div className="flex items-end justify-between gap-5 px-5 pb-6 md:px-8 md:pb-8">
        <p className="text-fog max-w-[480px] text-[17px] leading-[26px] tracking-[-0.2px] md:text-lg md:leading-7">
          <strong className="text-mist font-[510]">{title}</strong> {detail}
        </p>
        {href && (
          <SiteLink
            href={href}
            aria-label={`Learn more: ${title}`}
            className="text-mist focus-visible:outline-iris grid size-10 shrink-0 place-items-center overflow-hidden rounded-full text-[15px] ring-1 ring-white/10 transition-colors ring-inset group-hover/cell:bg-white/10 after:absolute after:inset-0 focus-visible:outline-2"
          >
            <span
              aria-hidden="true"
              className="ease-spring transition-transform duration-500 group-hover/cell:translate-x-1"
            >
              →
            </span>
          </SiteLink>
        )}
      </div>
    </article>
  );
}
