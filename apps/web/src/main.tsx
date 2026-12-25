import { RouterProvider } from '@tanstack/react-router';
import { StrictMode } from 'react';
import { createRoot, hydrateRoot } from 'react-dom/client';
import { createSiteRouter } from './router';
import './styles.css';

const container = document.getElementById('root');
const router = createSiteRouter();
const app = (
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>
);

if (container?.dataset.prerendered === window.location.pathname) {
  router.ssr = { manifest: undefined };
  router.load().then(() => hydrateRoot(container, app));
} else if (container) {
  container.replaceChildren();
  createRoot(container).render(app);
}
