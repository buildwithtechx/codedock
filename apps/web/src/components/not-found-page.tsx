import { ButtonLink } from '#/components/design/button-link';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';

export function NotFoundPage() {
  return (
    <Page>
      <PageHero
        align="center"
        label="404"
        title="This page is not here."
        description="The address may have changed, or the page may have been removed."
      >
        <ButtonLink href="/">Back to home</ButtonLink>
        <ButtonLink href="/templates" variant="quiet">
          Browse templates
        </ButtonLink>
      </PageHero>
    </Page>
  );
}
