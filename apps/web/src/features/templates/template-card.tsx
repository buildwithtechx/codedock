import { Link } from '@tanstack/react-router';
import { SiteLink } from '#/components/site-link';
import { productLinks } from '#/lib/product-links';
import type { AppCatalogEntry } from './app-catalog.generated';
import { TemplateIcon } from './template-icon';
import type { TemplateRecipe } from './template-recipes';

interface Props {
  recipe: TemplateRecipe;
  catalogEntry?: AppCatalogEntry;
}

const cardStyles =
  'group flex min-h-[260px] animate-rise flex-col rounded-lg border border-white/8 p-6 transition-colors duration-300 hover:bg-panel focus-visible:outline-2 focus-visible:outline-iris';

export function TemplateCard({ recipe, catalogEntry }: Props) {
  const body = (
    <>
      <span className="text-fog flex items-start justify-between gap-3 text-[13px]">
        <TemplateIcon id={recipe.id} />
        <span className="text-right leading-5">
          {recipe.workflow}
          {catalogEntry?.verified && (
            <>
              <br />
              Verified
            </>
          )}
        </span>
      </span>
      <h2 className="text-snow mt-7 text-[17px] font-[510]">{recipe.name}</h2>
      <p className="text-fog mt-1.5 flex-1 text-[15px] leading-6">{recipe.description}</p>
      <span className="text-mist mt-6 flex gap-1.5 text-sm">
        {catalogEntry ? 'View details' : 'Open setup guide'}
        <span
          aria-hidden="true"
          className="ease-glide transition-transform duration-500 group-hover:translate-x-1"
        >
          →
        </span>
      </span>
    </>
  );

  return catalogEntry ? (
    <Link to="/templates/$templateId" params={{ templateId: recipe.id }} className={cardStyles}>
      {body}
    </Link>
  ) : (
    <SiteLink href={`${productLinks.docs}${recipe.docsPath}`} className={cardStyles}>
      {body}
    </SiteLink>
  );
}
