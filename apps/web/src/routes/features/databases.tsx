import { createFileRoute } from '@tanstack/react-router';
import { featureContent } from '#/features/content/feature-content';
import { DatabasesPage } from '#/features/databases/databases-page';
import { pageHead } from '#/lib/seo';

const content = featureContent.databases;
export const Route = createFileRoute('/features/databases')({
  head: () => pageHead('/features/databases', content.title, content.description),
  component: DatabasesPage,
});
