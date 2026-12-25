import { Link } from '@tanstack/react-router';
import { FeatureGrid } from '#/components/design/feature-grid';
import { type AppCatalogEntry, appCatalog } from './app-catalog.generated';
import { TemplateIcon } from './template-icon';

const relatedCount = 3;

function findRelated({ id, category }: AppCatalogEntry) {
  const others = appCatalog.filter((entry) => entry.id !== id);
  const sameCategory = others.filter((entry) => entry.category === category);
  const remaining = others.filter((entry) => entry.category !== category && entry.verified);
  return [...sameCategory, ...remaining].slice(0, relatedCount);
}

export function RelatedTemplates({ entry }: { entry: AppCatalogEntry }) {
  return (
    <section className="pb-28 md:pb-40">
      <h2 className="text-snow mb-8 px-2 text-[17px] font-[510] md:px-8">More templates</h2>
      <FeatureGrid className="md:grid-cols-3">
        {findRelated(entry).map(({ id, name, description }) => (
          <Link
            key={id}
            to="/templates/$templateId"
            params={{ templateId: id }}
            className="group bg-night hover:bg-panel focus-visible:outline-iris p-6 transition-colors duration-300 focus-visible:outline-2 focus-visible:-outline-offset-2 md:p-8"
          >
            <TemplateIcon id={id} />
            <h3 className="text-snow mt-7 text-[17px] font-[510]">{name}</h3>
            <p className="text-fog mt-1.5 text-[15px] leading-6">{description}</p>
          </Link>
        ))}
      </FeatureGrid>
    </section>
  );
}
