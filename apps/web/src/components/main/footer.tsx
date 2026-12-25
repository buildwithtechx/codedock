import { HarborArtwork } from '#/features/harbor/harbor-artwork';
import { footerGroups } from '../../lib/navigation';
import { productLinks } from '../../lib/product-links';
import { CodedockMark } from '../icons/codedock-mark';
import { DiscordIcon } from '../icons/discord-icon';
import { GithubIcon } from '../icons/github-icon';
import { SiteLink } from '../site-link';

export function Footer() {
  return (
    <footer className="bg-night font-inter text-snow border-t border-white/8 text-[13px]">
      <div className="mx-auto max-w-[1392px] px-6 pt-14 group-has-data-scene/site:pb-14 md:px-14">
        <nav
          aria-label="Footer navigation"
          className="grid grid-cols-2 gap-x-8 gap-y-10 sm:grid-cols-3 lg:grid-cols-6"
        >
          <SiteLink
            href="/"
            aria-label="Codedock home"
            className="group flex h-fit w-fit items-center gap-2 text-[17px] font-[590] tracking-[-0.3px]"
          >
            <CodedockMark className="ease-spring size-6 transition-transform duration-700 group-hover:rotate-180" />
            Codedock
          </SiteLink>
          {footerGroups.map((group) => (
            <div key={group.label}>
              <h2 className="mb-2 leading-[22px] font-[510]">{group.label}</h2>
              <ul>
                {group.items.map((item) => (
                  <li key={item.href}>
                    <SiteLink
                      href={item.href}
                      className="text-fog hover:text-snow block py-2.5 transition-colors duration-100 md:py-[5px]"
                    >
                      {item.label}
                    </SiteLink>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </nav>
        <div className="text-haze mt-16 flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
          <p>&copy; {new Date().getFullYear()} Codedock. Source licensed under Apache-2.0.</p>
          <div className="flex items-center gap-5">
            <SiteLink
              href={productLinks.github}
              aria-label="View the source on GitHub"
              className="ease-spring hover:text-snow transition duration-500 hover:-translate-y-1"
            >
              <GithubIcon className="size-4" />
            </SiteLink>
            <SiteLink
              href={productLinks.discord}
              aria-label="Join the Discord community"
              className="ease-spring hover:text-snow transition duration-500 hover:-translate-y-1"
            >
              <DiscordIcon className="size-4" />
            </SiteLink>
          </div>
        </div>
        <div className="mt-14 group-has-data-scene/site:hidden md:mt-20">
          <HarborArtwork />
        </div>
      </div>
    </footer>
  );
}
