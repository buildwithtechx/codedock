import { Check } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { RollingText } from '#/components/design/rolling-text';

export type BackupStatus = 'scheduled' | 'running' | 'paused';

interface Props {
  name: string;
  logo: AppLogoName;
  schedule: string;
  status: BackupStatus;
  delay: number;
}

const statusOrder: BackupStatus[] = ['scheduled', 'running', 'paused'];

export function BackupRow({ name, logo, schedule, status, delay }: Props) {
  const enabled = status !== 'paused';
  const transitionDelay = `${delay}ms`;
  return (
    <div className="relative flex h-10 items-center gap-3">
      <span
        className={`grid size-4 place-items-center rounded ring-1 ring-white/14 transition-colors duration-300 ring-inset ${enabled ? 'bg-[#5e55d6]' : ''}`}
        style={{ transitionDelay }}
      >
        <Check
          strokeWidth={3}
          className={`ease-glide size-[11px] text-white transition-transform duration-500 ${enabled ? '' : 'scale-0'}`}
          style={{ transitionDelay }}
        />
      </span>
      <span
        className={`text-mist flex flex-1 items-center gap-3 transition-opacity duration-500 ${enabled ? '' : 'opacity-45'}`}
        style={{ transitionDelay }}
      >
        <AppLogo name={logo} className="size-[18px]" />
        {name}
      </span>
      <span
        className={`transition-colors duration-500 ${status === 'running' ? 'text-snow' : 'text-fog'}`}
      >
        <RollingText
          options={[schedule, 'Backing up', 'Paused']}
          active={statusOrder.indexOf(status)}
          align="end"
        />
      </span>
      {status === 'running' && (
        <span
          aria-hidden="true"
          className="animate-progress bg-iris absolute inset-x-0 bottom-0 h-px origin-left motion-reduce:hidden"
        />
      )}
    </div>
  );
}
