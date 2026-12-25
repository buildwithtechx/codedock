import { createFileRoute } from '@tanstack/react-router';
import { ChangelogPage } from '#/features/changelog/changelog-page';
import { pageHead } from '#/lib/seo';

export const Route = createFileRoute('/changelog')({
  component: ChangelogPage,
  head: () =>
    pageHead(
      '/changelog',
      'Development updates',
      'Follow Codedock development, release notes and source changes in the public repository.'
    ),
});
