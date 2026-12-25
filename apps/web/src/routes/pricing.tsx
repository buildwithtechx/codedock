import { createFileRoute } from '@tanstack/react-router';
import { PricingPage } from '#/features/pricing/pricing-page';
import { pageHead } from '#/lib/seo';

export const Route = createFileRoute('/pricing')({
  component: PricingPage,
  head: () =>
    pageHead(
      '/pricing',
      'Pricing',
      'Run the Apache-2.0 licensed Codedock software on your own servers, or visit Codedock Cloud for current plan availability and pricing.'
    ),
});
