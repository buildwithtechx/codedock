import { createFileRoute } from '@tanstack/react-router';
import { AgenciesPage } from '#/features/agencies/agencies-page';
import { solutionContent } from '#/features/content/solution-content';
import { pageHead } from '#/lib/seo';

const content = solutionContent.agencies;
export const Route = createFileRoute('/solutions/agencies')({
  head: () => pageHead('/solutions/agencies', content.title, content.description),
  component: AgenciesPage,
});
