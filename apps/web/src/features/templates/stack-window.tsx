import { Box } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import { isAppLogoName } from '#/components/design/app-logo-names';
import { StatusMark } from '#/components/design/status-mark';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import type { AppCatalogEntry } from './app-catalog.generated';
import { TemplateIcon } from './template-icon';

const restingSteps = 6;

function serviceState(index: number, step: number) {
  if (step > index) return { status: 'done', label: 'Running' } as const;
  if (step === index) return { status: 'running', label: 'Starting' } as const;
  return { status: 'waiting', label: 'Waiting' } as const;
}

export function StackWindow({ entry }: { entry: AppCatalogEntry }) {
  const [ref, inView] = useInView<HTMLElement>();
  const { id, name, services } = entry;
  const step = useSequence(services.length + restingSteps, 1000, inView);
  const running = Math.min(step, services.length);

  return (
    <WindowFrame>
      <section ref={ref} aria-label={`Services in ${name}`}>
        <div className="flex items-center gap-4 p-6">
          <TemplateIcon id={id} />
          <div className="flex-1">
            <h2 className="text-snow text-[15px] font-[510]">{name}</h2>
            <p className="text-fog mt-0.5 text-[13px]">
              {services.length} {services.length === 1 ? 'service' : 'services'}
            </p>
          </div>
          <span aria-hidden="true" className="text-fog text-[13px] tabular-nums">
            {running} of {services.length} running
          </span>
        </div>
        <div aria-hidden="true" className="h-px bg-white/8">
          <div
            className="bg-iris ease-glide h-px origin-left transition-transform duration-1000"
            style={{ transform: `scaleX(${running / services.length})` }}
          />
        </div>
        <ul className="px-6 py-2">
          {services.map((service, index) => {
            const { status, label } = serviceState(index, step);
            return (
              <li
                key={service}
                className="flex h-13 items-center gap-3.5 border-t border-white/6 first:border-t-0"
              >
                {isAppLogoName(service) ? (
                  <AppLogo name={service} className="size-4.5" />
                ) : (
                  <Box aria-hidden="true" strokeWidth={1.6} className="text-fog size-4.5" />
                )}
                <span className="font-code min-w-0 flex-1 truncate text-[13px]">{service}</span>
                <span aria-hidden="true" className="text-fog flex items-center gap-2.5 text-[13px]">
                  {label}
                  <StatusMark status={status} />
                </span>
              </li>
            );
          })}
        </ul>
      </section>
    </WindowFrame>
  );
}
