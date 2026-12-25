export function cleanBaseUrl(url: string): string {
  return url.trim().replace(/\/+$/, '');
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/**
 * Unwraps the standard backend `{ status, message, data }` envelope when present,
 * otherwise returns the raw payload as-is.
 */
export function unwrapData<T>(payload: unknown): T {
  if (
    isRecord(payload) &&
    'data' in payload &&
    payload.data !== undefined &&
    payload.data !== null
  ) {
    return payload.data as T;
  }
  return payload as T;
}

/**
 * Extracts an array from raw arrays, `{ data: [...] }`, paginated
 * `{ data: { records: [...] } }`, or `{ data: { items: [...] } }` responses.
 */
export function unwrapArray<T>(payload: unknown): T[] {
  if (Array.isArray(payload)) {
    return payload as T[];
  }
  if (!isRecord(payload)) {
    return [];
  }

  if (Array.isArray(payload.data)) {
    return payload.data as T[];
  }
  if (isRecord(payload.data)) {
    if (Array.isArray(payload.data.records)) {
      return payload.data.records as T[];
    }
    if (Array.isArray(payload.data.items)) {
      return payload.data.items as T[];
    }
  }
  if (Array.isArray(payload.records)) {
    return payload.records as T[];
  }
  if (Array.isArray(payload.items)) {
    return payload.items as T[];
  }

  return [];
}

export async function apiRequest<T>(
  url: string,
  token: string,
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const base = cleanBaseUrl(url);
  const path = endpoint.startsWith('/') ? endpoint : `/${endpoint}`;
  const fullUrl = `${base}${path}`;

  const headers = new Headers(options.headers || {});
  headers.set('Accept', 'application/json');
  if (token) {
    headers.set('Authorization', `Bearer ${token.trim()}`);
  }
  if (options.body && typeof options.body === 'string' && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(fullUrl, { ...options, headers });

  if (!res.ok) {
    const errorText = await res.text().catch(() => res.statusText);
    let parsedMessage = errorText;
    try {
      const parsed = JSON.parse(errorText);
      parsedMessage = parsed.message || parsed.error || errorText;
    } catch {
      // Keep plain text
    }
    throw new Error(`[${res.status}] ${parsedMessage || res.statusText}`);
  }

  if (res.status === 204) {
    return {} as T;
  }

  const contentType = res.headers.get('content-type') || '';
  if (contentType.includes('application/json')) {
    return (await res.json()) as T;
  }

  return (await res.text()) as unknown as T;
}
