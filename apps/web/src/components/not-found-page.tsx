import { ButtonLink } from '#/components/design/button-link';
import { PageHero } from '#/components/design/page-hero';
import { LostArtwork } from '#/features/lost/lost-artwork';

export function NotFoundPage() {
  return (
    <section data-scene className="relative h-[max(780px,calc(100svh-73px))] overflow-hidden">
      <LostArtwork />
      <div className="pointer-events-none relative px-4 [&_a]:pointer-events-auto">
        <PageHero
          align="center"
          title="This page is lost at sea."
          description="The address may have changed, or the page may have been removed."
        >
          <ButtonLink href="/">Back to home</ButtonLink>
          <ButtonLink href="/templates" variant="quiet">
            Browse templates
          </ButtonLink>
        </PageHero>
      </div>
    </section>
  );
}
