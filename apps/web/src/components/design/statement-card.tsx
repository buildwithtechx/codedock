import type { ReactNode } from 'react';
import { type SiteHref, SiteLink } from '#/components/site-link';

interface Props {
  statement: string;
  title: string;
  detail: string;
  href: SiteHref;
  icon: ReactNode;
  className: string;
  children?: ReactNode;
}

export function StatementCard({
  statement,
  title,
  detail,
  href,
  icon,
  className,
  children,
}: Props) {
  return (
    <SiteLink
      href={href}
      className={`group/card text-night ease-spring focus-visible:outline-iris relative flex min-h-[300px] flex-col justify-between overflow-hidden rounded-lg px-5.5 py-6 transition-transform duration-700 hover:-translate-y-1.5 focus-visible:outline-2 focus-visible:outline-offset-3 md:min-h-[480px] md:px-8 ${className}`}
    >
      {children}
      <p className="relative max-w-[560px] text-[26px] leading-[31px] tracking-[-0.7px] text-balance md:text-[32px] md:leading-9">
        {statement}
      </p>
      <span className="relative flex items-center gap-4.5">
        {icon}
        <span className="border-night/12 border-l pl-4.5 text-[13px] leading-5">
          <strong className="font-[510]">{title}</strong>
          <br />
          <span className="text-night/65">
            {detail}{' '}
            <span
              aria-hidden="true"
              className="ease-spring inline-block transition-transform duration-500 group-hover/card:translate-x-1.5"
            >
              →
            </span>
          </span>
        </span>
      </span>
    </SiteLink>
  );
}
