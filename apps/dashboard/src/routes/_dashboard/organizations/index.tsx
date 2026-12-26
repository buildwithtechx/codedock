import { createFileRoute, Link } from '@tanstack/react-router';
import { Building, Loader2, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { Button } from '@codedock/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@codedock/ui/card';
import { CreateOrganizationModal } from '#/features/organizations';
import { useDeleteOrganization, useListOrganizations } from '#/hooks/use-organizations';
import type { Organization } from '#/interfaces/organizations';

export const Route = createFileRoute('/_dashboard/organizations/')({
  component: OrganizationsPage,
});

function OrganizationsPage() {
  const { data: orgs, isLoading } = useListOrganizations();
  const [createOpen, setCreateOpen] = useState(false);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="font-medium text-2xl text-foreground tracking-tight">Organizations</h1>
          <p className="mt-1 text-muted-foreground text-sm">Manage your workspaces and teams.</p>
        </div>

        <Button onClick={() => setCreateOpen(true)} className="gap-2 rounded-lg">
          <Plus className="h-4 w-4" />
          New organization
        </Button>
      </div>

      {isLoading ? (
        <div className="flex justify-center p-12">
          <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
        </div>
      ) : orgs?.length === 0 ? (
        <div className="flex h-64 flex-col items-center justify-center rounded-xl border border-dashed bg-card/40">
          <Building className="mb-4 h-8 w-8 text-muted-foreground" />
          <h3 className="font-bold text-foreground text-lg tracking-tight">No organizations yet</h3>
          <p className="mt-1 text-center text-muted-foreground text-sm">
            Create an organization to collaborate with your team.
          </p>
          <Button className="mt-6 gap-2 rounded-lg" onClick={() => setCreateOpen(true)}>
            <Plus className="h-4 w-4" />
            Create organization
          </Button>
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
          {orgs?.map((org) => (
            <OrganizationCard key={org.id} org={org} canDelete={(orgs?.length ?? 0) > 1} />
          ))}
        </div>
      )}

      <CreateOrganizationModal open={createOpen} onOpenChange={setCreateOpen} />
    </div>
  );
}

function OrganizationCard({ org, canDelete }: { org: Organization; canDelete: boolean }) {
  const { mutateAsync: deleteOrg, isPending } = useDeleteOrganization();

  const handleDelete = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    if (!window.confirm('Are you sure you want to delete this organization?')) return;
    try {
      await deleteOrg(org.id);
      toast.success('Organization deleted');
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : 'Failed to delete organization');
    }
  };

  return (
    <Link to="/organizations/$organizationId" params={{ organizationId: org.id }}>
      <Card className="cursor-pointer transition-colors hover:border-primary/50">
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
          <CardTitle className="font-medium text-sm">{org.name}</CardTitle>
          <Building className="h-4 w-4 text-muted-foreground" />
        </CardHeader>
        <CardContent>
          <CardDescription className="text-xs">
            Created at {new Date(org.createdAt).toLocaleDateString()}
          </CardDescription>
          {canDelete && (
            <div className="mt-4 flex justify-end">
              <Button
                variant="outline"
                size="icon"
                onClick={handleDelete}
                disabled={isPending}
                aria-label={`Delete organization ${org.name}`}
                className="size-8 text-muted-foreground hover:border-destructive/50 hover:bg-destructive/10 hover:text-destructive"
              >
                {isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Trash2 className="h-4 w-4" />
                )}
              </Button>
            </div>
          )}
        </CardContent>
      </Card>
    </Link>
  );
}
