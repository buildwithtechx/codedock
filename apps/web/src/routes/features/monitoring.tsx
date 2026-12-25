import { createFileRoute } from '@tanstack/react-router';
import { featureContent } from '#/features/content/feature-content';
import { MonitoringPage } from '#/features/monitoring/monitoring-page';
import { pageHead } from '#/lib/seo';

const content = featureContent.monitoring;
export const Route = createFileRoute('/features/monitoring')({
  head: () => pageHead('/features/monitoring', content.title, content.description),
  component: MonitoringPage,
});
