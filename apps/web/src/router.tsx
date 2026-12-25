import { createRouter, type RouterHistory } from '@tanstack/react-router';
import { routeTree } from './routeTree.gen';

export function createSiteRouter(history?: RouterHistory) {
  return createRouter({
    routeTree,
    history,
    scrollRestoration: !history,
    defaultPreload: 'viewport',
    defaultPreloadStaleTime: 0,
    defaultPreloadGcTime: 10_000,
  });
}

declare module '@tanstack/react-router' {
  interface Register {
    router: ReturnType<typeof createSiteRouter>;
  }
}
