import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { SiteLink } from '#/components/site-link';
import { comparisons } from './comparisons';

const comparisonIds = [
  'coolify',
  'dokploy',
  'portainer',
  'caprover',
  'dokku',
  'vercel',
  'render',
] as const satisfies readonly (keyof typeof comparisons)[];

export function ComparisonHub() {
  return (
    <Page>
      <PageHero
        title="A clearer choice for your next deployment."
        description="Managed hosting, self-hosted PaaS, and container administration solve different problems. Compare the workflow, ownership, and operational responsibility that matter to you."
      />
      <ul className="group/list px-2 pb-28 md:px-8 md:pb-40">
        {comparisonIds.map((id, index) => (
          <li
            key={id}
            className="animate-rise border-t border-white/8 last:border-b"
            style={{ animationDelay: `${200 + index * 60}ms` }}
          >
            <SiteLink
              href={`/vs/${id}`}
              className="group focus-visible:outline-iris flex flex-col items-start gap-x-10 gap-y-1 py-6 transition-opacity duration-300 focus-visible:outline-2 md:flex-row md:items-baseline md:justify-between md:py-7 md:group-hover/list:opacity-35 md:hover:opacity-100!"
            >
              <h2 className="text-snow text-[34px] leading-10 font-[590] tracking-[-0.02em] md:text-[52px] md:leading-14">
                {comparisons[id].name}
              </h2>
              <p className="text-fog flex items-baseline gap-5 text-[15px] leading-6 md:text-right">
                {comparisons[id].tagline}
                <span
                  aria-hidden="true"
                  className="text-mist ease-glide hidden transition-transform duration-500 group-hover:translate-x-1 md:block"
                >
                  →
                </span>
              </p>
            </SiteLink>
          </li>
        ))}
      </ul>
    </Page>
  );
}
