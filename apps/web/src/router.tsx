import { createRouter, type RouterHistory } from '@tanstack/react-router';
import { routeTree } from './routeTree.gen';

function keepEarlyScroll() {
  let started = false;
  return () => {
    const scrolledEarly = !started && window.scrollY > 0;
    started = true;
    return !scrolledEarly;
  };
}

export function createSiteRouter(history?: RouterHistory) {
  return createRouter({
    routeTree,
    history,
    scrollRestoration: history ? false : keepEarlyScroll(),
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
