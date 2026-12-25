import { useEffect, useState } from 'react';
import { productLinks } from '../../lib/product-links';
import { CodedockMark } from '../icons/codedock-mark';
import { GithubIcon } from '../icons/github-icon';
import { SiteLink } from '../site-link';
import { DesktopNavigation } from './desktop-navigation';
import { MobileNavigation } from './mobile-navigation';

export function Header() {
  const [stars, setStars] = useState<number | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    fetch('/api/github-stars', { signal: controller.signal })
      .then((res) => (res.ok ? res.json() : null))
      .then((data) => {
        if (!controller.signal.aborted && Number.isSafeInteger(data?.stars) && data.stars > 0) {
          setStars(data.stars);
        }
      })
      .catch(() => {});
    return () => controller.abort();
  }, []);

  const formattedStars =
    stars != null
      ? new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 })
          .format(stars)
          .toLowerCase()
      : null;

  return (
    <header className="bg-night font-inter text-snow sticky top-0 z-40 border-b border-white/8">
      <div className="mx-auto flex h-[73px] max-w-[1392px] items-center justify-between gap-4 px-6 md:px-14">
        <SiteLink
          href="/"
          aria-label="Codedock home"
          className="group flex h-11 shrink-0 items-center gap-2 text-[17px] font-[590] tracking-[-0.3px]"
        >
          <CodedockMark className="ease-spring size-6 transition-transform duration-700 group-hover:rotate-180" />
          Codedock
        </SiteLink>
        <div className="flex items-center gap-1">
          <DesktopNavigation />
          <span aria-hidden="true" className="mx-3 hidden h-4 w-px bg-white/10 lg:block" />
          <SiteLink
            href={productLinks.github}
            aria-label="Codedock on GitHub"
            className="text-fog hover:text-snow flex h-8 items-center gap-1.5 rounded-full px-3 text-[13px] transition-colors duration-100 hover:bg-white/8"
          >
            <GithubIcon className="size-4" />
            {formattedStars && <span>★ {formattedStars}</span>}
          </SiteLink>
          <SiteLink
            href={productLinks.cloud}
            className="text-night ease-spring ml-2 hidden h-8 items-center rounded-full bg-[#e5e5e6] px-3 text-[13px] font-[510] transition duration-500 hover:scale-104 hover:bg-white active:scale-95 sm:flex"
          >
            Open Cloud
          </SiteLink>
          <MobileNavigation />
        </div>
      </div>
    </header>
  );
}
