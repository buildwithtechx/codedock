import { createEnv } from '@t3-oss/env-core';
import * as z from 'zod/mini';

export const env = createEnv({
  clientPrefix: 'VITE_',

  client: {
    VITE_SITE_NAME: z._default(z.string().check(z.minLength(1)), 'Codedock'),
    VITE_SITE_URL: z._default(z.url(), 'https://codedock.run'),
    VITE_PUBLIC_POSTHOG_KEY: z.optional(z.string()),
    VITE_PUBLIC_POSTHOG_HOST: z._default(z.string(), 'https://us.i.posthog.com'),
    VITE_PUBLIC_POSTHOG_DEFAULTS: z._default(z.string(), '2026-01-30'),
  },

  runtimeEnv: import.meta.env,
  emptyStringAsUndefined: true,
});
