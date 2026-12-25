import { useState } from 'react';
import { Button } from '@codedock/ui/button';
import { useClusterDatabaseBackups, useClusterDatabaseCredentials } from '#/hooks/use-clusters';
import type { ClusterDatabase, DatabaseAction } from '#/interfaces/databases';
export function ClusterDatabaseCard({
  projectId,
  record,
  onAction,
}: {
  projectId: string;
  record: ClusterDatabase;
  onAction: (action: DatabaseAction) => void;
}) {
  const [showBackups, setShowBackups] = useState(false);
  const credentials = useClusterDatabaseCredentials(projectId, record.clusterId, record.id);
  const backups = useClusterDatabaseBackups(projectId, record.clusterId, record.id, showBackups);
  return (
    <article className="space-y-2 rounded border p-3">
      <div className="flex justify-between">
        <strong>{record.spec.name}</strong>
        <span>{record.status}</span>
      </div>
      <p className="text-sm">
        {record.spec.engine} /{' '}
        {record.spec.instances === 1 ? 'Standalone' : '3 replicated instances'} /{' '}
        {record.spec.storageGiB} GiB per instance
      </p>
      {record.error && (
        <p role="alert" className="text-destructive">
          {record.error}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button variant="outline" onClick={() => onAction('recover')}>
          Review recovery
        </Button>
        <Button
          variant="outline"
          disabled={record.status !== 'READY' || credentials.isPending}
          onClick={() => credentials.mutate()}
        >
          Show connection
        </Button>
        {record.spec.engine === 'postgres' && record.spec.s3DestinationId && (
          <>
            <Button variant="outline" onClick={() => onAction('backup')}>
              Review backup
            </Button>
            <Button variant="outline" onClick={() => onAction('restore')}>
              Restore into new database
            </Button>
            <Button variant="ghost" onClick={() => setShowBackups(!showBackups)}>
              Backup history
            </Button>
          </>
        )}
      </div>
      {credentials.error && <p role="alert">{credentials.error.message}</p>}
      {credentials.data && (
        <div className="space-y-1 rounded bg-muted p-3">
          <p className="text-sm">Private cluster DNS; use from workloads in this cluster.</p>
          <pre className="overflow-auto whitespace-pre-wrap text-xs">
            {JSON.stringify(credentials.data.data, null, 2)}
          </pre>
          <Button variant="ghost" onClick={() => credentials.reset()}>
            Hide credentials
          </Button>
        </div>
      )}
      {showBackups && (
        <div>
          {backups.error && <p role="alert">{backups.error.message}</p>}
          {backups.data?.data.map((backup) => (
            <p key={backup.name} className="text-xs">
              {backup.name} / {backup.phase} / {backup.stoppedAt ?? backup.startedAt} {backup.error}
            </p>
          ))}
        </div>
      )}
    </article>
  );
}
