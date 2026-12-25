import { BackLink } from '#/components/design/back-link';
import { FeatureGrid } from '#/components/design/feature-grid';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { TextLink } from '#/components/design/text-link';
import { productLinks } from '#/lib/product-links';
import { ComparisonSources } from './comparison-sources';
import { comparisons } from './comparisons';
import { Round } from './round';

export function ComparisonPage({ id }: { id: keyof typeof comparisons }) {
  const content = comparisons[id];
  return (
    <Page>
      <PageHero
        align="center"
        label={<BackLink href="/vs">All comparisons</BackLink>}
        title={content.tagline}
        description={content.description}
      />
      <div className="mx-auto max-w-[1080px] px-2 md:px-0">
        <div
          aria-hidden="true"
          className="hidden grid-cols-[1fr_220px_1fr] items-baseline gap-x-10 pb-8 text-[32px] font-[590] tracking-[-0.02em] lg:grid"
        >
          <span className="text-snow text-right">Codedock</span>
          <span className="text-haze text-center text-[15px] font-normal tracking-normal">vs</span>
          <span className="text-fog">{content.name}</span>
        </div>
        {content.rows.map((row) => (
          <Round key={row.criterion} row={row} name={content.name} />
        ))}
      </div>
      <div className="py-16 md:py-24">
        <FeatureGrid className="md:grid-cols-2">
          <section className="bg-night text-fog p-6 text-[15px] leading-6 md:p-8">
            <h2 className="text-snow mb-3 text-xl font-[510]">When Codedock fits</h2>
            <p className="mb-6">{content.codedockFit}</p>
            <TextLink href={productLinks.installation}>Start self-hosting</TextLink>
          </section>
          <section className="bg-night text-fog p-6 text-[15px] leading-6 md:p-8">
            <h2 className="text-snow mb-3 text-xl font-[510]">When {content.name} fits</h2>
            <p>{content.alternativeFit}</p>
          </section>
        </FeatureGrid>
      </div>
      <div className="pb-28">
        <ComparisonSources sources={content.sources} />
      </div>
    </Page>
  );
}
