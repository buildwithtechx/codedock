import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';

const NON_RETRIABLE_STATUSES = new Set([400, 401, 403, 404, 409, 422]);

function extractHttpStatus(error: unknown): number | undefined {
  if (!error || typeof error !== 'object') return undefined;
  const err = error as { status?: number; statusCode?: number; response?: { status?: number } };
  return err.status ?? err.statusCode ?? err.response?.status;
}

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (failureCount, error) => {
        const status = extractHttpStatus(error);
        if (status !== undefined && NON_RETRIABLE_STATUSES.has(status)) {
          return false;
        }
        return failureCount < 1;
      },
      refetchOnWindowFocus: false,
      staleTime: 30_000,
      gcTime: 5 * 60_000,
    },
  },
});

export function getContext() {
  return {
    queryClient,
  };
}

export default function TanstackQueryProvider({ children }: { children: ReactNode }) {
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}
