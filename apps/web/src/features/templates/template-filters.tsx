import { Search } from 'lucide-react';

interface Props {
  search: string;
  category: string;
  categories: string[];
  onSearch: (search: string) => void;
  onCategory: (category: string) => void;
}

export function TemplateFilters({ search, category, categories, onSearch, onCategory }: Props) {
  return (
    <div className="flex flex-col-reverse gap-6 lg:sticky lg:top-28 lg:self-start">
      <fieldset className="flex flex-wrap gap-x-5 gap-y-1 lg:flex-col lg:items-start">
        <legend className="sr-only">Filter by category</legend>
        {categories.map((item) => (
          <button
            key={item}
            type="button"
            aria-pressed={category === item}
            onClick={() => onCategory(item)}
            className={`focus-visible:outline-iris py-2.5 text-[15px] transition-colors duration-300 focus-visible:outline-2 lg:py-1.5 ${category === item ? 'text-snow font-[510]' : 'text-fog hover:text-mist'}`}
          >
            {item}
          </button>
        ))}
      </fieldset>
      <label className="focus-within:ring-iris flex h-10 w-full items-center gap-2.5 rounded-full bg-white/4 px-4 ring-1 ring-white/8 transition-shadow ring-inset">
        <Search aria-hidden="true" className="text-fog size-4" />
        <span className="sr-only">Search template recipes</span>
        <input
          value={search}
          onChange={(event) => onSearch(event.target.value)}
          placeholder="Search templates"
          type="search"
          className="text-snow placeholder:text-haze min-w-0 flex-1 bg-transparent text-base outline-none md:text-sm"
        />
      </label>
    </div>
  );
}
