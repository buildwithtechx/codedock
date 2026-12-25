import { cleanBaseUrl, unwrapData } from './client';

function emitLine(rawLine: string, onLine: (line: string) => void): void {
  const trimmed = rawLine.trim();
  if (trimmed.startsWith('data:')) {
    onLine(trimmed.replace(/^data:\s*/, ''));
  } else if (trimmed && !trimmed.startsWith(':')) {
    onLine(trimmed);
  }
}

export function streamRuntimeLogs(
  url: string,
  token: string,
  appId: string,
  onLine: (line: string) => void,
  onError: (err: Error) => void
): AbortController {
  const controller = new AbortController();
  const base = cleanBaseUrl(url);
  const streamUrl = `${base}/api/services/${encodeURIComponent(appId)}/runtime/logs/stream`;

  (async () => {
    try {
      const response = await fetch(streamUrl, {
        method: 'GET',
        headers: {
          Authorization: `Bearer ${token.trim()}`,
          Accept: 'text/event-stream, application/json',
        },
        signal: controller.signal,
      });

      if (!response.ok || !response.body) {
        throw new Error(`Log stream failed (${response.status}: ${response.statusText})`);
      }

      const contentType = response.headers.get('content-type') || '';
      if (contentType.includes('application/json')) {
        const json = await response.json();
        const data = unwrapData<unknown>(json);
        const text =
          typeof data === 'string'
            ? data
            : typeof data === 'object' && data !== null && 'logs' in data
              ? String((data as { logs?: unknown }).logs ?? '')
              : '';
        for (const line of text.split('\n')) {
          if (line.trim()) {
            onLine(line);
          }
        }
        return;
      }

      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      while (!controller.signal.aborted) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop() ?? '';

        for (const line of lines) {
          emitLine(line, onLine);
        }
      }

      if (!controller.signal.aborted && buffer.trim()) {
        emitLine(buffer, onLine);
      }
    } catch (err: unknown) {
      if (!controller.signal.aborted) {
        onError(err instanceof Error ? err : new Error(String(err)));
      }
    }
  })();

  return controller;
}
