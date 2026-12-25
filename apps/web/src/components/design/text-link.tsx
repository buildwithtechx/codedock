import type { ReactNode } from 'react';
import { type SiteHref, SiteLink } from '#/components/site-link';

interface Props {
  href: SiteHref;
  children: ReactNode;
}

export function TextLink({ href, children }: Props) {
  return (
    <SiteLink
      href={href}
      className="tap-target group/link text-mist hover:text-snow focus-visible:outline-iris inline-flex gap-1.5 text-sm transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-3"
    >
      {children}
      <span
        aria-hidden="true"
        className="ease-spring transition-transform duration-500 group-hover/link:translate-x-1.5"
      >
        →
      </span>
    </SiteLink>
  );
}
