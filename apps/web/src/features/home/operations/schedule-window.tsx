import { ArtWindow } from '#/components/design/art-window';
import { Pill } from '#/components/design/pill';
import { RollingText } from '#/components/design/rolling-text';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { TickingClock } from './ticking-clock';

const names = ['Sync inventory', 'Send reminders', 'Clean up uploads'];
const amounts = ['2', '30', '7'];
const units = ['hours', 'minutes', 'days'];
const commands = [
  'node jobs/sync-inventory.js',
  'node jobs/send-reminders.js',
  'node jobs/clean-uploads.js',
];
const results = [
  'Last run finished in 8 seconds',
  'Last run finished in 3 seconds',
  'Last run finished in 21 seconds',
];

export function ScheduleWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const active = useSequence(names.length, 3800, inView);

  return (
    <ArtWindow className="h-[420px] w-[560px] max-w-[calc(100%-40px)] p-6.5 md:top-[78px] md:max-w-[calc(100%-90px)]">
      <div ref={ref}>
        <div className="text-mist flex items-center gap-3.5 text-xl font-[510]">
          <TickingClock turns={active} />
          <RollingText options={names} active={active} />
        </div>
        <div className="mt-6.5 rounded-[10px] p-4.5 ring-1 ring-white/6 ring-inset">
          <Pill active>Schedule</Pill>
          <div className="text-mist mt-4 flex flex-wrap items-center gap-2.5">
            Every
            <Pill>
              <RollingText options={amounts} active={active} align="center" />
            </Pill>
            <Pill>
              <RollingText options={units} active={active} align="center" />
            </Pill>
            on <Pill>worker</Pill>
          </div>
        </div>
        <p className="text-fog mt-6">Command</p>
        <p className="font-code text-mist mt-2.5 flex h-12 items-center rounded-[10px] bg-white/3 px-3.5 text-xs md:px-4 md:text-sm">
          <RollingText options={commands} active={active} />
        </p>
        <p className="text-fog mt-5.5">
          <RollingText options={results} active={active} />
        </p>
      </div>
    </ArtWindow>
  );
}
