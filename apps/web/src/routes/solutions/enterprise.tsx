import { createFileRoute } from '@tanstack/react-router';
import { solutionContent } from '#/features/content/solution-content';
import { FleetPage } from '#/features/fleet/fleet-page';
import { pageHead } from '#/lib/seo';

const content = solutionContent.enterprise;
export const Route = createFileRoute('/solutions/enterprise')({
  head: () => pageHead('/solutions/enterprise', content.title, content.description),
  component: FleetPage,
});
