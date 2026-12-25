import { createFileRoute } from '@tanstack/react-router';
import { solutionContent } from '#/features/content/solution-content';
import { SelfHostedPage } from '#/features/self-hosted/self-hosted-page';
import { pageHead } from '#/lib/seo';

const content = solutionContent['self-hosted'];
export const Route = createFileRoute('/solutions/self-hosted')({
  head: () => pageHead('/solutions/self-hosted', content.title, content.description),
  component: SelfHostedPage,
});
