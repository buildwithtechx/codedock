import { AppLogo } from '#/components/design/app-logo';
import { FeatureGrid } from '#/components/design/feature-grid';
import { StatusMark } from '#/components/design/status-mark';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { clientProjects } from './client-projects';

const environments = ['Staging', 'Production'];

export function ProjectBoard() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(clientProjects.length * environments.length, 1300, inView);
  const activeProject = Math.floor(step / environments.length);
  const activeEnvironment = step % environments.length;

  return (
    <div ref={ref} aria-hidden="true">
      <FeatureGrid className="sm:grid-cols-2 lg:grid-cols-3">
        {clientProjects.map(({ client, project, services }, index) => (
          <div
            key={client}
            className={`p-6 text-sm transition-colors duration-700 md:p-8 ${index === activeProject ? 'bg-panel' : 'bg-night'}`}
          >
            <div className="flex items-start justify-between">
              <div>
                <p className="text-snow text-[15px] font-[510]">{project}</p>
                <p className="text-fog mt-0.5">{client}</p>
              </div>
              <div className="flex gap-2.5">
                {services.map((service) => (
                  <AppLogo key={service} name={service} className="size-5" />
                ))}
              </div>
            </div>
            <div className="text-fog mt-8 flex gap-6 text-[13px] sm:mt-14">
              {environments.map((environment, position) => (
                <span key={environment} className="flex items-center gap-2">
                  <StatusMark
                    status={
                      index === activeProject && position === activeEnvironment ? 'running' : 'done'
                    }
                  />
                  {environment}
                </span>
              ))}
            </div>
          </div>
        ))}
      </FeatureGrid>
    </div>
  );
}
