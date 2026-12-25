import { Database } from 'lucide-react';
import { useState } from 'react';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { ArtWindow } from '#/components/design/art-window';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { BackupRow, type BackupStatus } from './backup-row';

const databases: { name: string; logo: AppLogoName; schedule: string }[] = [
  { name: 'PostgreSQL', logo: 'postgres', schedule: 'Every 6 hours' },
  { name: 'MySQL', logo: 'mysql', schedule: 'Daily' },
  { name: 'MongoDB', logo: 'mongodb', schedule: 'Daily' },
  { name: 'Redis', logo: 'redis', schedule: 'Weekly' },
];

const settings = [
  { label: 'Destination', value: 'S3-compatible storage' },
  { label: 'Retention', value: '14 backups' },
];

export function BackupWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const [enabled, setEnabled] = useState(true);
  const running = useSequence(databases.length + 1, 2400, inView && enabled) - 1;

  const statusOf = (index: number): BackupStatus => {
    if (!enabled) return 'paused';
    return index === running ? 'running' : 'scheduled';
  };

  return (
    <ArtWindow className="h-[420px] w-[480px] max-w-[calc(100%-40px)] px-6 py-5 md:top-[78px] md:max-w-[calc(100%-90px)]">
      <div ref={ref}>
        <div className="text-mist flex items-center justify-between pb-3.5 font-[510]">
          <span className="flex items-center gap-[9px]">
            <Database className="text-fog size-4" />
            Automatic backups
          </span>
          <button
            type="button"
            role="switch"
            aria-checked={enabled}
            aria-label="Toggle the example backups"
            onClick={() => setEnabled((current) => !current)}
            className={`tap-target focus-visible:outline-iris pointer-events-auto h-5 w-9 rounded-full p-[3px] transition-colors duration-300 focus-visible:outline-2 focus-visible:outline-offset-2 ${enabled ? 'bg-[#5e55d6]' : 'bg-white/15'}`}
          >
            <span
              className={`ease-spring block size-3.5 rounded-full bg-white transition-transform duration-600 ${enabled ? 'translate-x-4' : ''}`}
            />
          </button>
        </div>
        {databases.map(({ name, logo, schedule }, index) => (
          <BackupRow
            key={name}
            name={name}
            logo={logo}
            schedule={schedule}
            status={statusOf(index)}
            delay={index * 70}
          />
        ))}
        <dl className="mt-3 space-y-3.5 border-t border-white/5 pt-4">
          {settings.map(({ label, value }) => (
            <div key={label} className="flex justify-between">
              <dt className="text-fog">{label}</dt>
              <dd className="text-mist">{value}</dd>
            </div>
          ))}
        </dl>
      </div>
    </ArtWindow>
  );
}
