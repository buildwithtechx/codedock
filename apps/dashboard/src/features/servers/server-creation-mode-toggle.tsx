import { Cloud, Cpu, Server as ServerIcon } from 'lucide-react';
import { cn } from '#/lib/utils';

export type ServerCreationMode = 'remote' | 'local' | 'hetzner';

const modes = [
  { id: 'remote', label: 'Remote SSH Server', icon: ServerIcon, cloudOnly: false },
  { id: 'local', label: 'Local Docker Node', icon: Cpu, cloudOnly: false },
  { id: 'hetzner', label: 'Hetzner Cloud', icon: Cloud, cloudOnly: true },
] as const;

export function ServerCreationModeToggle({
  mode,
  onChange,
  isCloud = false,
}: {
  mode: ServerCreationMode;
  onChange: (mode: ServerCreationMode) => void;
  isCloud?: boolean;
}) {
  const visibleModes = isCloud ? modes : modes.filter((entry) => !entry.cloudOnly);
  return (
    <div className="flex flex-wrap items-center gap-2">
      {visibleModes.map((entry) => (
        <button
          key={entry.id}
          type="button"
          onClick={() => onChange(entry.id)}
          className={cn(
            'flex items-center gap-2 rounded-lg border px-3.5 py-2 font-medium text-xs transition-colors',
            mode === entry.id
              ? 'border-primary bg-primary/10 text-primary'
              : 'border-border/80 bg-card text-muted-foreground hover:bg-muted/40 hover:text-foreground'
          )}
        >
          <entry.icon className="h-4 w-4" />
          {entry.label}
        </button>
      ))}
    </div>
  );
}
