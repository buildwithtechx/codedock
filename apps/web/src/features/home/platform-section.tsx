import { Reveal } from '#/components/design/reveal';
import { SectionHeading } from '#/components/design/section-heading';
import type { SiteHref } from '#/components/site-link';
import { SiteLink } from '#/components/site-link';
import { productLinks } from '#/lib/product-links';

const capabilities: { title: string; detail: string; href: SiteHref }[] = [
  {
    title: 'Worker servers',
    detail:
      'Connect additional Linux hosts over SSH, with a preflight check before anything is deployed.',
    href: '/solutions/enterprise',
  },
  {
    title: 'Access and secrets',
    detail:
      'Owner, admin and member roles, scoped API tokens and an encrypted vault for credentials.',
    href: `${productLinks.docs}/operations/teams/`,
  },
  {
    title: 'API and extensions',
    detail: 'Work through the REST API, the VS Code extension, or the desktop and mobile apps.',
    href: `${productLinks.docs}/api/`,
  },
];

export function PlatformSection() {
  return (
    <section className="mx-auto max-w-[1392px] px-4 py-18 md:px-6 md:py-32">
      <SectionHeading title="Infrastructure you can build on" />
      <div className="mt-11 grid gap-9 md:mt-22 md:grid-cols-3 md:gap-0">
        {capabilities.map(({ title, detail, href }, index) => (
          <Reveal
            key={title}
            delay={index * 120}
            className="px-2 md:border-white/8 md:px-8 md:not-first:border-l"
          >
            <h3 className="text-snow text-[15px] font-[510]">{title}</h3>
            <p className="text-fog mt-1 max-w-[330px] text-[15px] leading-6">{detail}</p>
            <SiteLink
              href={href}
              aria-label={`Learn more: ${title}`}
              className="tap-target group text-fog hover:text-snow focus-visible:outline-iris mt-4 inline-flex gap-1 text-sm transition-colors focus-visible:outline-2"
            >
              Learn more
              <span
                aria-hidden="true"
                className="ease-spring transition-transform duration-500 group-hover:translate-x-1.5"
              >
                →
              </span>
            </SiteLink>
          </Reveal>
        ))}
      </div>
    </section>
  );
}
