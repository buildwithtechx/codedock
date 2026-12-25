import { CalendarClock, Terminal } from 'lucide-react';
import { Field, SECTION_TONES, Section } from './job-form-sections';

const inputCls =
  'w-full rounded-xl border border-border/60 bg-background px-3 py-2 text-foreground text-sm outline-none transition-colors focus:border-primary/50';

interface JobBasicsSectionProps {
  label: string;
  onLabelChange: (val: string) => void;
  command: string;
  onCommandChange: (val: string) => void;
}

export function JobBasicsSection({
  label,
  onLabelChange,
  command,
  onCommandChange,
}: JobBasicsSectionProps) {
  return (
    <Section title="Basics" icon={<Terminal className="size-[18px]" />} tone={SECTION_TONES.basics}>
      <Field label="Name">
        <input
          value={label}
          onChange={(e) => onLabelChange(e.target.value)}
          placeholder="Nightly DB vacuum"
          className={inputCls}
          autoFocus
        />
      </Field>
      <Field label="Command">
        <textarea
          value={command}
          onChange={(e) => onCommandChange(e.target.value)}
          placeholder="pg_dump ... > /backups/db.sql"
          rows={3}
          spellCheck={false}
          className={`${inputCls} resize-y font-mono text-sm`}
        />
        <p className="mt-1.5 text-muted-foreground/60 text-xs">
          Runs on each selected server. Use docker run --rm for a container task.
        </p>
      </Field>
    </Section>
  );
}

interface JobScheduleSectionProps {
  scheduleType: 'recurring' | 'once' | 'manual';
  onScheduleTypeChange: (val: 'recurring' | 'once' | 'manual') => void;
  cron: string;
  onCronChange: (val: string) => void;
  runAt: string;
  onRunAtChange: (val: string) => void;
}

export function JobScheduleSection({
  scheduleType,
  onScheduleTypeChange,
  cron,
  onCronChange,
  runAt,
  onRunAtChange,
}: JobScheduleSectionProps) {
  return (
    <Section
      title="Schedule"
      icon={<CalendarClock className="size-[18px]" />}
      tone={SECTION_TONES.schedule}
    >
      <div className="flex flex-wrap gap-2">
        {(
          [
            ['recurring', 'Recurring (cron)'],
            ['once', 'Run once'],
            ['manual', 'Manual only'],
          ] as const
        ).map(([val, lbl]) => (
          <button
            key={val}
            type="button"
            onClick={() => onScheduleTypeChange(val)}
            className={`rounded-xl border px-3 py-1.5 font-medium text-xs transition-colors ${
              scheduleType === val
                ? 'border-primary/40 bg-primary/10 text-primary'
                : 'border-border/60 text-muted-foreground hover:text-foreground'
            }`}
          >
            {lbl}
          </button>
        ))}
      </div>

      {scheduleType === 'recurring' && (
        <Field label="Cron expression">
          <input
            value={cron}
            onChange={(e) => onCronChange(e.target.value)}
            placeholder="0 3 * * *"
            className={`${inputCls} font-mono`}
          />
          <p className="mt-1 text-muted-foreground/60 text-xs">UTC 5-field cron expression</p>
        </Field>
      )}

      {scheduleType === 'once' && (
        <Field label="Run at">
          <input
            type="datetime-local"
            value={runAt}
            onChange={(e) => onRunAtChange(e.target.value)}
            className={inputCls}
          />
        </Field>
      )}
    </Section>
  );
}
