import { useState } from 'react';
import { appCatalog } from './app-catalog.generated';
import { TemplateCard } from './template-card';
import { TemplateFilters } from './template-filters';
import { templateRecipes } from './template-recipes';

const catalogById = new Map(appCatalog.map((entry) => [entry.id, entry]));
const allCategories = 'All';
const categories = [allCategories, ...new Set(templateRecipes.map((recipe) => recipe.category))];

export function TemplateCatalog() {
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState(allCategories);
  const visible = templateRecipes.filter(
    (recipe) =>
      (category === allCategories || category === recipe.category) &&
      `${recipe.name} ${recipe.description} ${recipe.category} ${recipe.workflow}`
        .toLowerCase()
        .includes(search.toLowerCase().trim())
  );

  const resetFilters = () => {
    setSearch('');
    setCategory(allCategories);
  };

  return (
    <div className="grid gap-12 px-2 pt-6 pb-28 md:px-8 md:pt-12 md:pb-40 lg:grid-cols-[220px_1fr] lg:gap-16">
      <TemplateFilters
        search={search}
        category={category}
        categories={categories}
        onSearch={setSearch}
        onCategory={setCategory}
      />
      <div>
        <p aria-live="polite" className="text-fog text-[13px]">
          {visible.length} {visible.length === 1 ? 'recipe' : 'recipes'}
        </p>
        <div className="mt-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {visible.map((recipe) => (
            <TemplateCard
              key={recipe.id}
              recipe={recipe}
              catalogEntry={catalogById.get(recipe.id)}
            />
          ))}
        </div>
        {visible.length === 0 && (
          <div className="rounded-lg border border-white/8 p-12 text-center">
            <h2 className="text-lg font-[510]">No recipes match your search.</h2>
            <p className="text-fog mt-2 text-[15px]">Try another name or reset the filters.</p>
            <button
              type="button"
              onClick={resetFilters}
              className="text-night ease-glide mt-6 h-10 rounded-full bg-[#e5e5e6] px-4 text-[15px] font-[510] transition duration-500 hover:bg-white active:scale-95"
            >
              Reset filters
            </button>
          </div>
        )}
        <p className="text-fog mt-14 text-[13px] leading-5">
          Database workflows use Codedock's provisioning tools. Docker and Compose recipes require
          configuration; they are not automatic one-click installs.
        </p>
      </div>
    </div>
  );
}
