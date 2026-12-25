import { RefreshCw } from 'lucide-react';
import { Button } from '@codedock/ui/button';
import { useCancelDeployment, useDeploymentProgress } from '#/hooks/use-deployments';

const finished = new Set(['READY', 'FAILED', 'CANCELLED']);
const phases = [
  'PREPARING',
  'CLONING',
  'PULLING',
  'BUILDING',
  'STARTING',
  'READINESS',
  'ROUTING',
  'READY',
];

export function DeploymentProgress({ deploymentId }: { deploymentId: string }) {
  const progress = useDeploymentProgress(deploymentId);
  const cancel = useCancelDeployment();
  const status =
    (progress.data?.data as { status?: string; buildLogs?: string } | undefined)?.status ??
    'PREPARING';
  const buildLogs =
    (progress.data?.data as { status?: string; buildLogs?: string } | undefined)?.buildLogs ??
    'Waiting for deployment…';
  return (
    <div className="space-y-4">
      <p aria-live="polite">Deployment: {status}</p>
      <div className="flex flex-wrap gap-2">
        {phases.map((phase) => (
          <span
            key={phase}
            className={`rounded-md border px-2 py-1 text-xs ${status === phase ? 'bg-primary text-primary-foreground' : ''}`}
          >
            {phase.toLowerCase()}
          </span>
        ))}
      </div>
      {progress.isError && (
        <p role="alert" className="text-destructive">
          Progress unavailable.{' '}
          <Button variant="outline" onClick={() => void progress.refetch()} className="gap-1.5">
            <RefreshCw className={`size-3.5 ${progress.isFetching ? 'animate-spin' : ''}`} />
            Retry
          </Button>
        </p>
      )}
      <pre className="max-h-80 overflow-auto rounded-md bg-muted p-3 text-xs">{buildLogs}</pre>
      {!finished.has(status) && (
        <Button
          variant="destructive"
          disabled={cancel.isPending || cancel.isSuccess}
          onClick={() =>
            cancel.mutate(
              { deploymentId },
              {
                onSuccess: () => {
                  void progress.refetch();
                },
              }
            )
          }
        >
          {cancel.isSuccess ? 'Cancellation requested' : 'Cancel deployment'}
        </Button>
      )}
      {cancel.isError && (
        <p role="alert" className="text-destructive">
          {cancel.error.message}
        </p>
      )}
    </div>
  );
}
