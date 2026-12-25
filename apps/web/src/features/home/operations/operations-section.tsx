import { FeatureCell } from '#/components/design/feature-cell';
import { FeatureGrid } from '#/components/design/feature-grid';
import { SectionHeading } from '#/components/design/section-heading';
import { BackupWindow } from './backup-window';
import { ScheduleWindow } from './schedule-window';

export function OperationsSection() {
  return (
    <section className="mx-auto max-w-[1392px] px-4 py-18 md:px-6 md:py-32">
      <SectionHeading
        title="Operations on autopilot."
        detail="Automate backups and recurring work."
      />
      <div className="mt-11 md:mt-20">
        <FeatureGrid className="lg:grid-cols-2">
          <FeatureCell
            title="Database backups."
            detail="Scheduled backups to local or S3-compatible storage, with retention."
            href="/features/databases"
            size="large"
          >
            <BackupWindow />
          </FeatureCell>
          <FeatureCell
            title="Scheduled jobs."
            detail="Run recurring commands alongside your services on a cron schedule."
            size="large"
          >
            <ScheduleWindow />
          </FeatureCell>
        </FeatureGrid>
      </div>
    </section>
  );
}
