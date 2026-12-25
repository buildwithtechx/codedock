import { BackLink } from '#/components/design/back-link';
import { ButtonLink } from '#/components/design/button-link';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { Reveal } from '#/components/design/reveal';
import { productLinks } from '#/lib/product-links';
import { appCatalog } from './app-catalog.generated';
import { RelatedTemplates } from './related-templates';
import { SecretsSection } from './secrets-section';
import { StackWindow } from './stack-window';

export function TemplateDetail({ templateId }: { templateId: string }) {
  const entry = appCatalog.find((item) => item.id === templateId);

  if (!entry) {
    return (
      <Page>
        <PageHero
          label="Template library"
          title="Template not found"
          description={`No catalog entry matches “${templateId}”.`}
        >
          <ButtonLink href="/templates">Back to templates</ButtonLink>
        </PageHero>
      </Page>
    );
  }

  return (
    <Page>
      <div className="grid grid-cols-1 items-center gap-x-16 pb-16 lg:grid-cols-[1.1fr_1fr] lg:py-14">
        <PageHero
          label={<BackLink href="/templates">All templates</BackLink>}
          title={entry.name}
          description={entry.description}
        >
          <ButtonLink href={`${productLinks.docs}/deployments/templates/#${entry.id}`}>
            Open setup guide
          </ButtonLink>
          <span className="text-fog px-2 text-sm first-letter:uppercase">
            {entry.category}
            {entry.verified && ', verified'}
          </span>
        </PageHero>
        <Reveal delay={250}>
          <StackWindow key={entry.id} entry={entry} />
        </Reveal>
      </div>
      <SecretsSection secrets={entry.secrets} />
      <RelatedTemplates entry={entry} />
    </Page>
  );
}
