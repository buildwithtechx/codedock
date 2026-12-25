import { Button } from '@codedock/ui/button';
import { useLoadComposeStackConfig, useRunComposeStackAction } from '#/hooks/use-compose';
import { activeStackStates, type ComposeStack, stackResults } from './compose-stack-types';

export function ComposeStackCard({
  stack,
  onRefresh,
  onEdit,
}: {
  stack: ComposeStack;
  onRefresh: () => void;
  onEdit: (stack: ComposeStack, content: string) => void;
}) {
  const operation = useRunComposeStackAction(stack.projectId, stack.id);
  const load = useLoadComposeStackConfig(stack.projectId, stack.id);
  return (
    <article className="space-y-3 rounded-xl border p-4">
      <div className="flex items-center justify-between">
        <h3 className="font-medium">{stack.name}</h3>
        <span className="text-sm">{stack.status}</span>
      </div>
      <p className="text-muted-foreground text-xs">
        Revision {stack.revision}. Named volumes remain attached across redeployments.
      </p>
      {stack.error && (
        <p role="alert" className="text-destructive text-sm">
          {stack.error}
        </p>
      )}
      <ul className="space-y-1 text-sm">
        {stackResults(stack).map((service) => (
          <li key={service.containerId}>
            {service.name}: {service.state}; health {service.health}; exit {service.exitCode}
          </li>
        ))}
      </ul>
      <Button
        variant={activeStackStates.has(stack.status) ? 'destructive' : 'outline'}
        disabled={
          operation.isPending ||
          (operation.isSuccess &&
            operation.variables === 'cancel' &&
            activeStackStates.has(stack.status))
        }
        onClick={() =>
          operation.mutate(activeStackStates.has(stack.status) ? 'cancel' : 'deploy', {
            onSuccess: onRefresh,
          })
        }
      >
        {activeStackStates.has(stack.status) ? 'Cancel deployment' : 'Deploy saved configuration'}
      </Button>
      <Button
        variant="outline"
        disabled={load.isPending || activeStackStates.has(stack.status)}
        onClick={() =>
          load.mutate(undefined, {
            onSuccess: (response) => onEdit(response.data.stack, response.data.content),
          })
        }
      >
        Edit saved configuration
      </Button>
      {load.isError && (
        <p role="alert" className="text-destructive text-sm">
          {load.error.message}
        </p>
      )}
      {operation.isError && (
        <p role="alert" className="text-destructive text-sm">
          {operation.error.message}
        </p>
      )}
    </article>
  );
}
