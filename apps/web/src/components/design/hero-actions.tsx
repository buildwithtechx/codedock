import type { PageContent } from '#/features/content/page-content';
import { productLinks } from '#/lib/product-links';
import { ButtonLink } from './button-link';

export function HeroActions({ content }: { content: PageContent }) {
  return (
    <>
      <ButtonLink href={productLinks.installation}>Get started</ButtonLink>
      <ButtonLink href={`${productLinks.docs}${content.docsPath}`} variant="quiet">
        {content.docsLabel}
      </ButtonLink>
    </>
  );
}
