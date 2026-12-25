import { createSyncStoragePersister } from '@tanstack/query-sync-storage-persister';
import { type Query, QueryClient } from '@tanstack/react-query';
import { createMMKV, type MMKV } from 'react-native-mmkv';

const MMKV_INSTANCE_ID = 'codedock-mobile-storage';
const QUERY_CACHE_KEY = 'codedock-query-cache';

const NON_RETRIABLE_STATUSES = new Set([400, 401, 403, 404, 409, 422]);
const SENSITIVE_KEY_FRAGMENTS = ['credentials', 'reveal', 'token', 'secret', 'password'];

let mmkvInstance: MMKV | null = null;
const memoryFallback = new Map<string, string>();

function getStorage(): MMKV | null {
  if (mmkvInstance) return mmkvInstance;
  try {
    mmkvInstance = createMMKV({ id: MMKV_INSTANCE_ID });
    return mmkvInstance;
  } catch {
    return null;
  }
}

export const mmkvQueryStorage = {
  getItem: (key: string): string | null => {
    const storage = getStorage();
    return storage ? (storage.getString(key) ?? null) : (memoryFallback.get(key) ?? null);
  },
  setItem: (key: string, value: string): void => {
    const storage = getStorage();
    if (storage) {
      storage.set(key, value);
      return;
    }
    memoryFallback.set(key, value);
  },
  removeItem: (key: string): void => {
    const storage = getStorage();
    if (storage) {
      storage.remove(key);
      return;
    }
    memoryFallback.delete(key);
  },
};

function extractStatus(error: unknown): number | undefined {
  if (!error || typeof error !== 'object') return undefined;
  const err = error as { status?: number; statusCode?: number; response?: { status?: number } };
  return err.response?.status ?? err.statusCode ?? err.status;
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 24 * 60 * 60 * 1000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        const status = extractStatus(error);
        if (status !== undefined && NON_RETRIABLE_STATUSES.has(status)) return false;
        return failureCount < 2;
      },
    },
    mutations: {
      retry: 0,
    },
  },
});

export const queryPersister = createSyncStoragePersister({
  storage: mmkvQueryStorage,
  key: QUERY_CACHE_KEY,
  throttleTime: 1000,
});

export function shouldDehydrateQuery(query: Query): boolean {
  if (query.state.status !== 'success') return false;
  const keyText = query.queryKey
    .map((part) => (typeof part === 'string' ? part : JSON.stringify(part)))
    .join(':')
    .toLowerCase();
  return !SENSITIVE_KEY_FRAGMENTS.some((fragment) => keyText.includes(fragment));
}

export async function clearQueryCache(): Promise<void> {
  await queryClient.cancelQueries();
  queryClient.clear();
  mmkvQueryStorage.removeItem(QUERY_CACHE_KEY);
}
