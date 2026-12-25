import { ArrowLeft } from 'lucide-react';
import type { ReactNode } from 'react';
import type { SiteHref } from '#/components/site-link';
import { SiteLink } from '#/components/site-link';

interface Props {
  href: SiteHref;
  children: ReactNode;
}

export function BackLink({ href, children }: Props) {
  return (
    <SiteLink
      href={href}
      className="group text-mist hover:text-snow focus-visible:outline-iris mb-2 inline-flex h-9 items-center gap-2 rounded-full bg-white/5 pr-4 pl-3 text-sm font-[510] ring-1 ring-white/8 transition-colors duration-300 ring-inset hover:bg-white/10 focus-visible:outline-2"
    >
      <ArrowLeft
        aria-hidden="true"
        className="ease-glide size-4 transition-transform duration-500 group-hover:-translate-x-0.5"
      />
      {children}
    </SiteLink>
  );
}
