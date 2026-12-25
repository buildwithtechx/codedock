import { createFileRoute } from '@tanstack/react-router';
import { featureContent } from '#/features/content/feature-content';
import { DeploymentPage } from '#/features/deployment/deployment-page';
import { pageHead } from '#/lib/seo';

const content = featureContent['application-deployment'];
export const Route = createFileRoute('/features/application-deployment')({
  head: () => pageHead('/features/application-deployment', content.title, content.description),
  component: DeploymentPage,
});
