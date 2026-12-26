import { createFileRoute, Link } from '@tanstack/react-router';
import { Loader2, Plus } from 'lucide-react';
import { Button } from '@codedock/ui/button';
import { QueryErrorState } from '#/components/query-error-state';
import { ActionsHome } from '#/features/actions';
import { useRunners, useRuns, useWorkflows } from '#/hooks/use-actions';
import { useGetPublicSettings } from '#/hooks/use-settings';

export const Route = createFileRoute('/_dashboard/actions/')({
  component: ActionsIndexPage,
});

function ActionsIndexPage() {
  const { data: publicRes } = useGetPublicSettings();
  const isCloud = publicRes?.data?.cloudMode ?? false;

  const workflowsQuery = useWorkflows();
  const runsQuery = useRuns();
  const runnersQuery = useRunners();

  const isLoading = workflowsQuery.isLoading || runsQuery.isLoading || runnersQuery.isLoading;
  const isError = workflowsQuery.isError || runsQuery.isError || runnersQuery.isError;
  const error = workflowsQuery.error ?? runsQuery.error ?? runnersQuery.error;

  if (isLoading) {
    return (
      <div
        role="status"
        aria-label="Loading actions"
        className="flex h-64 items-center justify-center"
      >
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
        <span className="sr-only">Loading actions...</span>
      </div>
    );
  }

  if (isError) {
    return (
      <div className="space-y-6">
        <header className="flex flex-col items-start justify-between gap-4 sm:flex-row sm:items-center">
          <div>
            <h1 className="font-medium text-2xl text-foreground tracking-tight">Actions</h1>
            <p className="mt-1 text-muted-foreground text-sm">
              Your workflows. Your runners. One place to follow every job.
            </p>
          </div>
          <Button asChild className="rounded-xl">
            <Link to={'/actions/new' as never}>
              <Plus className="size-4" />
              New workflow
            </Link>
          </Button>
        </header>
        <QueryErrorState
          title="Could not load Actions"
          description={
            error instanceof Error ? error.message : 'Failed to load workflows and runners.'
          }
          onRetry={() => {
            void workflowsQuery.refetch();
            void runsQuery.refetch();
            void runnersQuery.refetch();
          }}
        />
      </div>
    );
  }

  return (
    <ActionsHome
      initialWorkflows={workflowsQuery.data ?? []}
      initialRuns={runsQuery.data ?? []}
      initialRunners={runnersQuery.data ?? []}
      isCloud={isCloud}
    />
  );
}
