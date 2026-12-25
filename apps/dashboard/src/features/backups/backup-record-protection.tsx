import { Button } from '@codedock/ui/button';
import { useUpdateBackupRecordProtection } from '#/hooks/use-backups';

export function BackupRecordProtection({
  recordId,
  until = 0,
}: {
  recordId: string;
  until?: number;
}) {
  const protectedRecord = until * 1000 > Date.now();
  const update = useUpdateBackupRecordProtection();
  return (
    <div className="space-y-1">
      <Button
        variant="outline"
        size="sm"
        disabled={update.isPending}
        onClick={() =>
          update.mutate({
            recordId,
            protectedUntil: protectedRecord ? 0 : Math.floor(Date.now() / 1000) + 30 * 86400,
          })
        }
      >
        {protectedRecord ? 'Remove protection' : 'Protect 30 days'}
      </Button>
      {protectedRecord && (
        <p className="text-muted-foreground text-xs">
          Protected until {new Date(until * 1000).toLocaleDateString()}
        </p>
      )}
      {update.error && (
        <p role="alert" className="text-destructive text-xs">
          {update.error.message}
        </p>
      )}
    </div>
  );
}
