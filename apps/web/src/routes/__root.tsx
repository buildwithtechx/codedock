import { TanStackDevtools } from '@tanstack/react-devtools';
import { createRootRoute, HeadContent, Outlet } from '@tanstack/react-router';
import { TanStackRouterDevtoolsPanel } from '@tanstack/react-router-devtools';
import { Footer } from '../components/main/footer';
import { Header } from '../components/main/header';
import { NotFoundPage } from '../components/not-found-page';
import { PosthogTracking } from '../components/posthog-tracking';
import { SmoothScroll } from '../components/smooth-scroll';
import { createMeta } from '../lib/seo';

export const Route = createRootRoute({
  head: () => ({
    meta: createMeta(),
  }),
  component: RootComponent,
  notFoundComponent: NotFoundPage,
});

function RootComponent() {
  return (
    <>
      <HeadContent />
      <PosthogTracking />
      <SmoothScroll />

      <div className="site-motion group/site dark bg-night font-inter text-snow overflow-x-clip">
        <a
          href="#main-content"
          className="focus:bg-snow focus:text-night sr-only focus:not-sr-only focus:absolute focus:z-50 focus:rounded-lg focus:p-4"
        >
          Skip to content
        </a>
        <Header />
        <main id="main-content" tabIndex={-1}>
          <Outlet />
        </main>
        <Footer />
      </div>

      {import.meta.env.DEV && (
        <TanStackDevtools
          config={{
            position: 'bottom-right',
          }}
          plugins={[
            {
              name: 'Tanstack Router',
              render: <TanStackRouterDevtoolsPanel />,
            },
          ]}
        />
      )}
    </>
  );
}
