import { Loader2 } from 'lucide-react';
import { useEffect, useState } from 'react';
import { toast } from 'sonner';

import { Button } from '@codedock/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@codedock/ui/dialog';
import { Input } from '@codedock/ui/input';
import { Label } from '@codedock/ui/label';
import { useInsertTableRow, useUpdateTableRow } from '#/hooks/use-databases';

interface RowEditorModalProps {
  isOpen: boolean;
  onClose: () => void;
  databaseId: string;
  tableName: string;
  columns: string[];
  initialData?: Record<string, unknown> | null;
}

export function RowEditorModal({
  isOpen,
  onClose,
  databaseId,
  tableName,
  columns,
  initialData,
}: RowEditorModalProps) {
  const [formData, setFormData] = useState<Record<string, string>>({});
  const insertRow = useInsertTableRow();
  const updateRow = useUpdateTableRow();
  const isEditing = !!initialData;
  const isPending = insertRow.isPending || updateRow.isPending;

  useEffect(() => {
    if (isOpen) {
      const initial = {} as Record<string, string>;
      for (const col of columns) {
        initial[col] = initialData ? String(initialData[col] ?? '') : '';
      }
      setFormData(initial);
    }
  }, [isOpen, initialData, columns]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const callbacks = {
      onSuccess: () => {
        toast.success(isEditing ? 'Row updated successfully' : 'Row added successfully');
        onClose();
      },
      onError: (error: Error) => {
        toast.error(error.message || 'Failed to save row');
      },
    };
    if (isEditing && initialData) {
      updateRow.mutate(
        { id: databaseId, table: tableName, payload: { keys: initialData, data: formData } },
        callbacks
      );
      return;
    }
    insertRow.mutate({ id: databaseId, table: tableName, payload: formData }, callbacks);
  };

  return (
    <Dialog open={isOpen} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-106.25">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>{isEditing ? 'Edit Row' : 'Add New Row'}</DialogTitle>
            <DialogDescription>
              {isEditing
                ? `Make changes to the row in ${tableName}.`
                : `Insert a new record into ${tableName}.`}
            </DialogDescription>
          </DialogHeader>
          <div className="grid max-h-[60vh] gap-4 overflow-y-auto py-4">
            {columns.map((col) => (
              <div key={col} className="grid grid-cols-4 items-center gap-4">
                <Label htmlFor={col} className="text-right">
                  {col}
                </Label>
                <Input
                  id={col}
                  value={formData[col] || ''}
                  onChange={(e) => setFormData({ ...formData, [col]: e.target.value })}
                  className="col-span-3 font-mono text-sm"
                />
              </div>
            ))}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              Save changes
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
