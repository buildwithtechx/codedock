import { defineConfig } from 'cf/config';

export default defineConfig({
  worker: {
    name: 'codedock-docs',
    compatibilityDate: '2026-12-25',
    assets: {
      notFoundHandling: '404-page',
    },
    // Uncomment once codedock.run is added as a zone in this Cloudflare account:
    // domains: ['docs.codedock.run'],
    observability: {
      enabled: true,
      traces: {
        enabled: true,
      },
    },
  },
});
