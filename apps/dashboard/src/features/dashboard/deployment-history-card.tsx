import { Button } from '@codedock/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@codedock/ui/dropdown-menu';
import { Link } from '@tanstack/react-router';
import {
  Ban,
  Check,
  Clock,
  Copy,
  ExternalLink,
  GitBranch,
  MoreVertical,
  Pin,
  Play,
  Rocket,
  RotateCcw,
} from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import {
  useCancelDeployment,
  useRetryDeployment,
  useRollback,
  useTogglePinDeployment,
  useTrigger,
} from '#/hooks/use-deployments';
import type { OrganizationDeployment } from '#/interfaces/services';

const activeStatuses = new Set(['PENDING', 'CLONING', 'PULLING', 'BUILDING']);
const successfulStatuses = new Set(['READY', 'ACTIVE', 'SUCCESS']);

function statusPill(status: string) {
  const normalized = status.toUpperCase();
  if (successfulStatuses.has(normalized))
    return 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400';
  if (normalized === 'FAILED') return 'bg-rose-500/10 text-rose-600 dark:text-rose-400';
  if (normalized === 'CANCELED' || normalized === 'REMOVED' || normalized === 'SLEPT')
    return 'bg-muted text-muted-foreground';
  return 'bg-amber-500/10 text-amber-600 dark:text-amber-400';
}

function statusLabel(status: string) {
  const normalized = status.toUpperCase();
  if (normalized === 'SUCCESS' || normalized === 'READY' || normalized === 'ACTIVE')
    return 'Deployed';
  return status
    .toLowerCase()
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (letter) => letter.toUpperCase());
}

function timeAgo(value: string) {
  const diff = Date.now() - new Date(value).getTime();
  const minutes = Math.floor(diff / 60_000);
  if (minutes < 1) return 'just now';
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days}d ago`;
  return `${Math.floor(days / 30)}mo ago`;
}

function buildDuration(deployment: OrganizationDeployment) {
  if (!deployment.finishedAt) return null;
  const seconds = Math.max(
    1,
    Math.round(
      (new Date(deployment.finishedAt).getTime() - new Date(deployment.createdAt).getTime()) / 1000
    )
  );
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  return `${minutes}m ${seconds % 60}s`;
}

export function DeploymentHistoryCard({ deployment }: { deployment: OrganizationDeployment }) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [copiedSha, setCopiedSha] = useState(false);
  const [pinned, setPinned] = useState(Boolean(deployment.pinned));
  const trigger = useTrigger();
  const rollback = useRollback();
  const retryMutation = useRetryDeployment();
  const cancel = useCancelDeployment();
  const togglePinMutation = useTogglePinDeployment();
  const normalized = deployment.status.toUpperCase();
  const isActive = activeStatuses.has(normalized);
  const canRetry = normalized === 'FAILED';
  const isReclaimed = deployment.artifactRetainedAt === null && successfulStatuses.has(normalized);
  const canRollback =
    (successfulStatuses.has(normalized) || normalized === 'FAILED') &&
    (!isReclaimed || !!deployment.commitHash);
  const duration = buildDuration(deployment);
  const commitHash = deployment.commitHash?.slice(0, 7);

  const togglePin = async () => {
    try {
      const res = await togglePinMutation.mutateAsync({ deploymentId: deployment.id });
      setPinned(res.data.pinned);
      toast.success(res.data.pinned ? 'Deployment pinned' : 'Deployment unpinned');
    } catch {
      toast.error('Failed to toggle pin');
    }
  };

  const redeploy = async () => {
    try {
      await trigger.mutateAsync({ serviceId: deployment.serviceId });
      toast.success('Redeploy started');
    } catch {
      toast.error('Failed to start redeploy');
    }
  };

  const retryDeploy = async () => {
    try {
      await retryMutation.mutateAsync({ deploymentId: deployment.id });
      toast.success('Retry started');
    } catch (err: unknown) {
      const apiErr = err as { response?: { data?: { error?: string } } };
      const msg = apiErr?.response?.data?.error || 'Failed to start retry';
      toast.error(msg);
    }
  };

  const rollbackTo = async () => {
    try {
      await rollback.mutateAsync({ deploymentId: deployment.id });
      toast.success('Rollback started');
    } catch {
      toast.error('Failed to start rollback');
    }
  };

  const cancelDeploy = async () => {
    try {
      await cancel.mutateAsync({ deploymentId: deployment.id });
      toast.success('Deployment canceled');
    } catch {
      toast.error('Failed to cancel deployment');
    }
  };

  return (
    <div className="group relative grid grid-cols-[auto_minmax(0,1fr)] items-start gap-x-3 gap-y-2 px-4 py-4 transition-colors first:rounded-t-2xl last:rounded-b-2xl hover:bg-muted/25 sm:flex sm:items-center sm:gap-4">
      <Link
        to="/deployments/$deploymentId"
        params={{ deploymentId: deployment.id }}
        aria-label={deployment.serviceName || deployment.projectName}
        className="absolute inset-0 z-0"
      />
      <div className="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-muted/45 transition-colors group-hover:bg-muted/65">
        <Rocket className="h-4 w-4 text-muted-foreground" />
      </div>
      <div className="min-w-0 flex-1">
        <div className="mb-0.5 flex flex-wrap items-center gap-2">
          <p className="min-w-0 truncate font-medium text-foreground text-sm">
            {deployment.serviceName || 'Unknown app'}
          </p>
          {deployment.version != null && (
            <span className="shrink-0 rounded-md bg-muted/60 px-1.5 py-0.5 font-medium font-mono text-muted-foreground text-xs">
              v{deployment.version}
            </span>
          )}
          <span
            className={`inline-flex shrink-0 items-center gap-1.5 rounded-full px-2 py-0.5 font-medium text-xs ${statusPill(deployment.status)}`}
          >
            {successfulStatuses.has(normalized) && (
              <span className="size-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
            )}
            {statusLabel(deployment.status)}
          </span>
          {deployment.trigger && (
            <span className="inline-flex shrink-0 items-center rounded-md border border-border/60 bg-background px-1.5 py-0.5 font-medium text-[11px] text-muted-foreground">
              {deployment.trigger}
            </span>
          )}
          {pinned && (
            <span className="inline-flex shrink-0 items-center gap-1 rounded-full bg-primary/10 px-2 py-0.5 font-medium text-primary text-xs">
              <Pin className="h-3 w-3 fill-current" />
              Pinned
            </span>
          )}
          {isReclaimed && (
            <span className="inline-flex shrink-0 items-center rounded-full bg-muted/80 px-2 py-0.5 font-medium text-muted-foreground text-xs">
              Reclaimed
            </span>
          )}
        </div>
        <div className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1">
          <p className="min-w-0 max-w-full truncate text-muted-foreground text-xs sm:max-w-[320px]">
            {deployment.commitMessage || deployment.trigger || 'Manual deployment'}
          </p>
          <span className="text-muted-foreground/40">·</span>
          <span className="shrink-0 text-muted-foreground text-xs">{deployment.projectName}</span>
          <span className="text-muted-foreground/40">·</span>
          <span className="shrink-0 text-muted-foreground text-xs">
            {timeAgo(deployment.createdAt)}
          </span>
          {duration && (
            <>
              <span className="text-muted-foreground/40">·</span>
              <span className="flex shrink-0 items-center gap-1 text-muted-foreground text-xs">
                <Clock className="h-3 w-3" />
                {duration}
              </span>
            </>
          )}
          {deployment.branch && (
            <>
              <span className="hidden text-muted-foreground/40 sm:inline">·</span>
              <span className="hidden min-w-0 items-center gap-1 text-muted-foreground text-xs sm:flex">
                <GitBranch className="h-3 shrink-0" />
                <span className="truncate">{deployment.branch}</span>
              </span>
            </>
          )}
        </div>
      </div>
      <div
        className={`relative col-start-2 flex shrink-0 items-center gap-2 ${menuOpen ? 'z-30' : 'z-10'}`}
      >
        {commitHash && (
          <button
            type="button"
            onClick={() => {
              void navigator.clipboard
                ?.writeText(deployment.commitHash || commitHash)
                .then(() => {
                  setCopiedSha(true);
                  setTimeout(() => setCopiedSha(false), 1500);
                })
                .catch(() => {});
            }}
            title="Copy commit SHA"
            aria-label={`Copy commit SHA ${commitHash}`}
            className="inline-flex items-center gap-1.5 rounded-md border border-border/60 bg-muted/30 px-2 py-1 font-mono text-muted-foreground text-xs transition-colors hover:bg-muted hover:text-foreground"
          >
            <span>{commitHash}</span>
            {copiedSha ? (
              <Check className="size-3 text-emerald-500" />
            ) : (
              <Copy className="size-3 opacity-70" />
            )}
          </button>
        )}
        <DropdownMenu onOpenChange={setMenuOpen}>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              aria-label={`Actions for ${deployment.serviceName}`}
              className="h-8 w-8 text-muted-foreground/50 hover:bg-muted/50 hover:text-foreground"
            >
              <MoreVertical className="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem asChild>
              <Link to="/deployments/$deploymentId" params={{ deploymentId: deployment.id }}>
                <ExternalLink className="h-4 w-4" />
                View details
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem onClick={redeploy} disabled={trigger.isPending}>
              <Rocket className="h-4 w-4" />
              Redeploy
            </DropdownMenuItem>
            {canRetry && (
              <DropdownMenuItem onClick={retryDeploy} disabled={retryMutation.isPending}>
                <Play className="h-4 w-4" />
                Retry deployment
              </DropdownMenuItem>
            )}
            {canRollback && (
              <DropdownMenuItem onClick={rollbackTo} disabled={rollback.isPending}>
                <RotateCcw className="h-4 w-4" />
                Roll back to this
              </DropdownMenuItem>
            )}
            <DropdownMenuItem onClick={togglePin}>
              <Pin className="h-4 w-4" />
              {pinned ? 'Unpin deployment' : 'Pin deployment'}
            </DropdownMenuItem>
            {isActive && (
              <DropdownMenuItem
                variant="destructive"
                onClick={cancelDeploy}
                disabled={cancel.isPending}
              >
                <Ban className="h-4 w-4" />
                Cancel deployment
              </DropdownMenuItem>
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </div>
  );
}
