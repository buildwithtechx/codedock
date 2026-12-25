import { createFileRoute } from '@tanstack/react-router';
import { PhilosophyPage } from '#/features/philosophy/philosophy-page';
import { pageHead } from '#/lib/seo';

export const Route = createFileRoute('/philosophy')({
  component: PhilosophyPage,
  head: () =>
    pageHead(
      '/philosophy',
      'Our philosophy',
      'Open-source infrastructure under Apache-2.0, built around tools you can inspect and servers you control.'
    ),
});
