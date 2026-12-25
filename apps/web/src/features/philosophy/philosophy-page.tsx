import { ButtonLink } from '#/components/design/button-link';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { productLinks } from '#/lib/product-links';
import { Principle } from './principle';
import { principles } from './principles';

export function PhilosophyPage() {
  return (
    <Page>
      <PageHero
        title="Infrastructure you can understand and own."
        description="Deploying should be approachable without hiding the infrastructure that keeps your services running."
      />
      {principles.map((principle) => (
        <Principle key={principle.title} {...principle} />
      ))}
      <div className="flex flex-wrap gap-3 border-t border-white/8 px-2 pt-14 pb-28 md:px-8 md:pb-40">
        <ButtonLink href={productLinks.github}>Explore the source</ButtonLink>
        <ButtonLink href={`${productLinks.github}/blob/main/LICENSE`} variant="quiet">
          Read the Apache-2.0 licence
        </ButtonLink>
      </div>
    </Page>
  );
}
