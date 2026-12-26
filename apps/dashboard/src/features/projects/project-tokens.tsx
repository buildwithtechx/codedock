import { Badge } from '@codedock/ui/badge';
import { Button } from '@codedock/ui/button';
import { Checkbox } from '@codedock/ui/checkbox';
import { Input } from '@codedock/ui/input';
import { Label } from '@codedock/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@codedock/ui/table';
import { Copy, Loader2, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { useGetProfile } from '#/hooks/use-profile';
import {
  useCreateToken,
  useDeleteToken,
  useListMembers,
  useListTokens,
} from '#/hooks/use-projects';

const TOKEN_SCOPE_OPTIONS = [
  {
    id: 'deployments:read',
    label: 'Deployments: Read',
    description: 'List deployments, previews, metrics, and admission status.',
  },
  {
    id: 'deployments:trigger',
    label: 'Deployments: Trigger',
    description: 'Trigger deploys, rollbacks, retries, pins, and cancels.',
  },
  {
    id: 'logs:read',
    label: 'Logs: Read',
    description: 'Read deployment build logs and service logs.',
  },
  {
    id: 'domains:read',
    label: 'Domains: Read',
    description: 'List domains, verification status, route rules, and protection.',
  },
  {
    id: 'domains:write',
    label: 'Domains: Write',
    description: 'Create, verify, and update domains, route rules, and protection.',
  },
  {
    id: 'domains:delete',
    label: 'Domains: Delete',
    description: 'Delete domains and route rules.',
  },
] as const;

const COARSE_PRESETS = [
  {
    id: 'deploy:manage',
    label: 'Deploy Manage',
    scopes: ['deployments:read', 'deployments:trigger', 'logs:read'],
  },
  {
    id: 'domain:manage',
    label: 'Domain Manage',
    scopes: ['domains:read', 'domains:write', 'domains:delete'],
  },
] as const;

function formatTokenDate(value?: string): string {
  if (!value) return '—';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleDateString();
}

export function ProjectTokens({ projectId }: { projectId: string }) {
  const { data: tokens, isLoading } = useListTokens(projectId);
  const { data: members } = useListMembers(projectId);
  const { data: profile } = useGetProfile();
  const { mutateAsync: createToken, isPending: isCreating } = useCreateToken();
  const { mutateAsync: deleteToken, isPending: isDeleting } = useDeleteToken();

  const instanceRole = String(profile?.data?.role ?? '');
  const isInstanceAdmin = instanceRole === 'owner' || instanceRole === 'admin';
  const currentUserRole =
    members?.data?.find(
      (m) => m.email === profile?.data?.email || (m.userId && m.userId === profile?.data?.id)
    )?.permission || 'member';

  const canManage =
    isInstanceAdmin || String(currentUserRole) === 'owner' || String(currentUserRole) === 'admin';

  const [name, setName] = useState('');
  const [selectedScopes, setSelectedScopes] = useState<string[]>(['deployments:read', 'logs:read']);
  const [scopeError, setScopeError] = useState<string | null>(null);
  const [newTokenValue, setNewTokenValue] = useState<string | null>(null);

  const toggleScope = (scopeId: string, checked: boolean) => {
    setScopeError(null);
    setSelectedScopes((prev) =>
      checked
        ? prev.includes(scopeId)
          ? prev
          : [...prev, scopeId]
        : prev.filter((s) => s !== scopeId)
    );
  };

  const togglePreset = (presetScopes: readonly string[]) => {
    setScopeError(null);
    setSelectedScopes((prev) => {
      const allSelected = presetScopes.every((s) => prev.includes(s));
      if (allSelected) {
        return prev.filter((s) => !presetScopes.includes(s));
      }
      return Array.from(new Set([...prev, ...presetScopes]));
    });
  };

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      setScopeError('Token name is required.');
      return;
    }
    if (selectedScopes.length === 0) {
      setScopeError('Select at least one scope for this API token.');
      return;
    }

    try {
      const res = await createToken({
        projectId,
        payload: { name: name.trim(), environmentId: '', scopes: selectedScopes },
      });
      setName('');
      setScopeError(null);
      setNewTokenValue(res?.data?.token ?? null);
      toast.success('Token created successfully');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to create token';
      toast.error(message);
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteToken({ projectId, id });
      toast.success('Token deleted successfully');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to delete token';
      toast.error(message);
    }
  };

  const copyToClipboard = (text: string) => {
    void navigator.clipboard.writeText(text);
    toast.success('Copied to clipboard');
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-2">
        <h2 className="text-lg font-medium">API Tokens</h2>
        <p className="text-muted-foreground text-sm">
          Create scoped API tokens to access the Codedock API for this specific project.
        </p>
      </div>

      {canManage && (
        <form
          onSubmit={handleCreate}
          className="border-border bg-muted/30 space-y-4 rounded-lg border p-4"
        >
          <div className="flex flex-wrap items-end gap-4">
            <div className="min-w-60 flex-1 space-y-2">
              <Label htmlFor="tokenName">Token Name</Label>
              <Input
                id="tokenName"
                placeholder="e.g. CI/CD Pipeline"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <Button type="submit" disabled={isCreating}>
              {isCreating ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <Plus className="mr-2 h-4 w-4" />
              )}
              Create Token
            </Button>
          </div>

          <div className="border-border/60 space-y-3 border-t pt-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <Label className="text-sm">Token Scopes</Label>
              <div className="flex flex-wrap items-center gap-2">
                {COARSE_PRESETS.map((preset) => {
                  const active = preset.scopes.every((s) => selectedScopes.includes(s));
                  return (
                    <Button
                      key={preset.id}
                      type="button"
                      size="sm"
                      variant={active ? 'default' : 'outline'}
                      onClick={() => togglePreset(preset.scopes)}
                    >
                      {preset.label}
                    </Button>
                  );
                })}
              </div>
            </div>

            <div className="grid gap-2 sm:grid-cols-2">
              {TOKEN_SCOPE_OPTIONS.map((scope) => {
                const checked = selectedScopes.includes(scope.id);
                return (
                  <label
                    key={scope.id}
                    htmlFor={`scope-${scope.id}`}
                    className="border-border/60 bg-background hover:bg-muted/40 flex cursor-pointer items-start gap-2.5 rounded-md border p-2.5"
                  >
                    <Checkbox
                      id={`scope-${scope.id}`}
                      checked={checked}
                      onCheckedChange={(state) => toggleScope(scope.id, state === true)}
                    />
                    <span className="space-y-0.5">
                      <span className="block text-xs leading-none font-medium">{scope.label}</span>
                      <span className="text-muted-foreground block font-mono text-[11px]">
                        {scope.id}
                      </span>
                      <span className="text-muted-foreground block text-xs">
                        {scope.description}
                      </span>
                    </span>
                  </label>
                );
              })}
            </div>

            {scopeError && (
              <p role="alert" className="text-destructive text-xs font-medium">
                {scopeError}
              </p>
            )}
          </div>
        </form>
      )}

      {newTokenValue && (
        <div className="space-y-2 rounded-lg border border-amber-200 bg-amber-50 p-4 dark:border-amber-900 dark:bg-amber-950/40">
          <h3 className="font-medium text-amber-800 dark:text-amber-200">Save your new token</h3>
          <p className="text-sm text-amber-700 dark:text-amber-300">
            This is the only time you will be able to see this token. Please save it somewhere safe.
          </p>
          <div className="mt-2 flex items-center gap-2">
            <code className="flex-1 rounded bg-amber-100 px-3 py-2 font-mono text-xs break-all text-amber-900 dark:bg-amber-900/50 dark:text-amber-100">
              {newTokenValue}
            </code>
            <Button
              type="button"
              variant="outline"
              size="icon"
              onClick={() => copyToClipboard(newTokenValue)}
            >
              <Copy className="h-4 w-4" />
            </Button>
          </div>
        </div>
      )}

      <div className="rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Scopes</TableHead>
              <TableHead>Created At</TableHead>
              <TableHead className="w-25" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={4} className="h-24 text-center">
                  <Loader2 className="text-muted-foreground mx-auto h-6 w-6 animate-spin" />
                </TableCell>
              </TableRow>
            ) : tokens?.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={4} className="text-muted-foreground h-24 text-center">
                  No API tokens found.
                </TableCell>
              </TableRow>
            ) : (
              tokens?.data?.map((token) => (
                <TableRow key={token.id}>
                  <TableCell className="font-medium">
                    <div>{token.name}</div>
                    {token.tokenPrefix && (
                      <div className="text-muted-foreground font-mono text-[11px]">
                        {token.tokenPrefix}…
                      </div>
                    )}
                  </TableCell>
                  <TableCell>
                    {token.scopes && token.scopes.length > 0 ? (
                      <div className="flex flex-wrap gap-1">
                        {token.scopes.map((scope) => (
                          <Badge key={scope} variant="secondary" className="font-mono text-[10px]">
                            {scope}
                          </Badge>
                        ))}
                      </div>
                    ) : (
                      <span className="text-muted-foreground text-xs">No scopes</span>
                    )}
                  </TableCell>
                  <TableCell>{formatTokenDate(token.createdAt)}</TableCell>
                  <TableCell>
                    {canManage && (
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                        onClick={() => handleDelete(token.id)}
                        disabled={isDeleting}
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
