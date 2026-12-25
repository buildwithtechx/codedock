import { createFileRoute } from '@tanstack/react-router';
import { LandingPage } from '../features/home/landing-page';
import { pageHead } from '../lib/seo';

export const Route = createFileRoute('/')({
  component: LandingPage,
  head: () =>
    pageHead(
      '/',
      'Ship fast. Own your infrastructure.',
      'Deploy applications, databases and services on your own Linux servers with Codedock, an open-source Go control plane with Docker and Traefik.'
    ),
});
