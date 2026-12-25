import type { ReactNode } from 'react';
import { type SiteHref, SiteLink } from '#/components/site-link';

interface Props {
  href: SiteHref;
  children: ReactNode;
  variant?: 'solid' | 'quiet';
}

const variants = {
  solid: 'bg-[#e5e5e6] text-night hover:bg-white',
  quiet: 'bg-white/5 text-snow ring-1 ring-white/5 ring-inset hover:bg-white/10',
};

export function ButtonLink({ href, children, variant = 'solid' }: Props) {
  return (
    <SiteLink
      href={href}
      className={`ease-spring focus-visible:outline-iris inline-flex h-10 items-center rounded-full px-4 text-[15px] font-[510] transition duration-500 hover:scale-[1.04] focus-visible:outline-2 focus-visible:outline-offset-3 active:scale-95 active:duration-100 ${variants[variant]}`}
    >
      {children}
    </SiteLink>
  );
}
