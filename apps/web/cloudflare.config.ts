import { defineConfig } from 'cf/config';

export default defineConfig({
  worker: {
    name: 'codedock-web',
    compatibilityDate: '2026-12-25',
    assets: {
      notFoundHandling: 'single-page-application',
    },
    // Uncomment once codedock.run is added as a zone in this Cloudflare account:
    // domains: ['codedock.run', 'www.codedock.run'],
    observability: {
      enabled: true,
      traces: {
        enabled: true,
      },
    },
  },
});
