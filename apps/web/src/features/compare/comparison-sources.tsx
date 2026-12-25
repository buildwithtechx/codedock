import { ExternalLink } from 'lucide-react';
import { SiteLink } from '#/components/site-link';
import { productLinks } from '#/lib/product-links';
import type { ComparisonContent } from './comparison-content';

const linkStyles =
  'tap-target inline-flex items-center gap-1.5 text-mist transition-colors duration-150 hover:text-snow';

export function ComparisonSources({ sources }: Pick<ComparisonContent, 'sources'>) {
  return (
    <section className="text-fog px-2 pt-4 text-[13px] leading-5 md:px-8">
      <h2 className="text-mist font-[510]">Sources & scope</h2>
      <p className="mt-2 max-w-3xl">
        Reviewed against official documentation on October 5, 2026. This compares the workflows
        described here, not every feature or plan. Check the vendor's current documentation before
        choosing a platform. Self-hosting still has hosting, bandwidth, storage, and maintenance
        costs.
      </p>
      <ul className="mt-4 flex flex-wrap gap-x-6 gap-y-6 md:gap-y-2">
        {sources.map((source) => (
          <li key={source.href}>
            <SiteLink href={source.href} target="_blank" rel="noreferrer" className={linkStyles}>
              {source.title}
              <ExternalLink aria-hidden="true" className="size-3" />
            </SiteLink>
          </li>
        ))}
        <li>
          <SiteLink href={productLinks.docs} className={linkStyles}>
            Codedock documentation
          </SiteLink>
        </li>
      </ul>
    </section>
  );
}
