import { Badge } from '@codedock/ui/badge';
import { Button } from '@codedock/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@codedock/ui/card';
import { Tabs, TabsList, TabsTrigger } from '@codedock/ui/tabs';
import { Textarea } from '@codedock/ui/textarea';
import { Check, Code2, Eye, EyeOff, RotateCcw } from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { toast } from 'sonner';
import { useGetSettings, useUpdateSettings } from '#/hooks/use-settings';
import { SettingsSection } from './settings-section';

const MAX_ERROR_PAGE_BYTES = 256 * 1024;
const PREVIEW_HOST = 'app.example.com';
const PREVIEW_STATES = ['503', '502', '504', '404', 'maintenance'] as const;

type PreviewStateKey = (typeof PREVIEW_STATES)[number];

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  return `${(bytes / 1024).toFixed(1)} KiB`;
}

export function ProxyErrorPageSettings() {
  const { data } = useGetSettings();
  const { mutateAsync: updateSettings, isPending } = useUpdateSettings();

  const [html, setHtml] = useState('');
  const [defaultPreviewHtml, setDefaultPreviewHtml] = useState('');
  const [showPreview, setShowPreview] = useState(false);
  const [previewState, setPreviewState] = useState<PreviewStateKey>('503');
  const [isLoadingPreview, setIsLoadingPreview] = useState(false);
  const lastSyncedRef = useRef<string | null>(null);

  useEffect(() => {
    if (!data?.data) return;
    const remote = data.data.proxyErrorPage ?? '';
    setHtml((current) => {
      if (lastSyncedRef.current === null || current === lastSyncedRef.current) {
        lastSyncedRef.current = remote;
        return remote;
      }
      return current;
    });
  }, [data?.data]);

  const hasCustomHtml = html.trim().length > 0;

  useEffect(() => {
    if (!showPreview || hasCustomHtml) return;
    const controller = new AbortController();
    setIsLoadingPreview(true);
    fetch(`/_codedock/errors/${previewState}?host=${encodeURIComponent(PREVIEW_HOST)}`, {
      headers: { Accept: 'text/html' },
      signal: controller.signal,
    })
      .then((res) => res.text())
      .then((text) => setDefaultPreviewHtml(text))
      .catch(() => {
        if (!controller.signal.aborted) {
          setDefaultPreviewHtml('');
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setIsLoadingPreview(false);
        }
      });
    return () => controller.abort();
  }, [showPreview, hasCustomHtml, previewState]);

  const byteCount = useMemo(() => new TextEncoder().encode(html).length, [html]);
  const isOverLimit = byteCount > MAX_ERROR_PAGE_BYTES;
  const savedValue = data?.data?.proxyErrorPage ?? '';
  const isDirty = html !== savedValue;
  const previewHtml = hasCustomHtml ? html.trim() : defaultPreviewHtml;

  const handleSave = async () => {
    if (isOverLimit) {
      toast.error(`Custom error page exceeds maximum size of ${MAX_ERROR_PAGE_BYTES} bytes`);
      return;
    }
    try {
      await updateSettings({ payload: { proxyErrorPage: html } });
      lastSyncedRef.current = html;
      toast.success(
        hasCustomHtml ? 'Custom proxy error page saved' : 'Reverted to default proxy error page'
      );
    } catch (err) {
      const message =
        err instanceof Error && err.message ? err.message : 'Failed to save proxy error page';
      toast.error(message);
    }
  };

  return (
    <SettingsSection
      collapsible
      icon={<Code2 className="h-4 w-4" />}
      title="Proxy Error Page"
      description="Customize the HTML shown for inactive domains, gateway errors (502/503/504), and maintenance mode."
    >
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="text-muted-foreground text-xs">
            Leave blank to use Codedock&apos;s built-in light/dark error template. Self-contained
            HTML only.
          </p>
          <Badge variant={isOverLimit ? 'destructive' : 'secondary'} className="font-mono text-xs">
            {formatBytes(byteCount)} / 256.0 KiB
          </Badge>
        </div>

        <Textarea
          value={html}
          onChange={(e) => setHtml(e.target.value)}
          placeholder="<!doctype html>..."
          rows={10}
          spellCheck={false}
          className="font-mono text-xs leading-relaxed"
          aria-label="Custom proxy error page HTML"
        />

        <div className="border-border/40 flex flex-wrap items-center justify-between gap-2 border-t pt-4">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setShowPreview((v) => !v)}
              className="gap-1.5"
            >
              {showPreview ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
              {showPreview ? 'Hide Preview' : 'Live Preview'}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => setHtml('')}
              disabled={html === ''}
              className="gap-1.5"
            >
              <RotateCcw className="h-3.5 w-3.5" />
              Reset to Default
            </Button>
          </div>

          <Button
            type="button"
            size="sm"
            onClick={handleSave}
            disabled={isPending || isOverLimit || !isDirty}
            className="gap-1.5"
          >
            <Check className="h-3.5 w-3.5" />
            {isPending ? 'Saving...' : 'Save Error Page'}
          </Button>
        </div>

        {showPreview && (
          <Card className="border-border/60 bg-muted/20 gap-3 border py-3">
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2 border-b px-3 pb-3">
              <CardTitle className="text-muted-foreground text-xs font-medium">
                {hasCustomHtml ? 'Previewing custom HTML (sandboxed)' : 'Previewing default page'}
              </CardTitle>
              {!hasCustomHtml && (
                <Tabs
                  value={previewState}
                  onValueChange={(value) => setPreviewState(value as PreviewStateKey)}
                >
                  <TabsList variant="default">
                    {PREVIEW_STATES.map((key) => (
                      <TabsTrigger key={key} value={key} className="font-mono text-xs">
                        {key}
                      </TabsTrigger>
                    ))}
                  </TabsList>
                </Tabs>
              )}
            </CardHeader>
            <CardContent className="px-3">
              {previewHtml && !isLoadingPreview ? (
                <iframe
                  sandbox=""
                  srcDoc={previewHtml}
                  title="Proxy error page preview"
                  className="border-border/60 bg-background h-80 w-full rounded-lg border"
                />
              ) : (
                <div className="border-border/60 text-muted-foreground flex h-40 items-center justify-center rounded-lg border border-dashed text-xs">
                  {isLoadingPreview
                    ? 'Loading default error page preview...'
                    : 'Preview unavailable in this environment.'}
                </div>
              )}
            </CardContent>
          </Card>
        )}
      </div>
    </SettingsSection>
  );
}
