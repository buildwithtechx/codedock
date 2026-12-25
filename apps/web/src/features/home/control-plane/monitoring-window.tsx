import { AppLogo } from '#/components/design/app-logo';
import { ArtWindow } from '#/components/design/art-window';
import { RollingText } from '#/components/design/rolling-text';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { LogStream } from './log-stream';
import { monitoredServices } from './monitored-services';
import { TrafficChart } from './traffic-chart';

const metrics = monitoredServices.map(({ metric }) => metric);

export function MonitoringWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const active = useSequence(monitoredServices.length, 5200, inView);
  const service = monitoredServices[active];

  return (
    <ArtWindow className="h-[440px] w-[calc(100%-40px)] md:top-[72px] md:w-[800px] md:max-w-[calc(100%-84px)]">
      <div ref={ref} className="flex h-full">
        <div className="relative hidden w-[210px] shrink-0 border-r border-white/5 px-3.5 py-4.5 md:block">
          <p className="text-mist h-[34px] px-2 font-[510]">Monitoring</p>
          <span
            aria-hidden="true"
            className="ease-glide absolute inset-x-3.5 top-[52px] h-7 rounded-md bg-white/6 transition-transform duration-600"
            style={{ transform: `translateY(${active * 28}px)` }}
          />
          {monitoredServices.map(({ name, logo }, index) => (
            <p
              key={name}
              className={`relative flex h-7 items-center gap-[9px] px-[9px] transition-colors duration-500 ${index === active ? 'text-snow' : 'text-[#9da2ab]'}`}
            >
              <AppLogo name={logo} />
              {name}
            </p>
          ))}
        </div>
        <div className="min-w-0 flex-1 px-5 py-5 md:px-6.5">
          <div className="flex justify-between">
            <span className="text-mist font-[510]">
              <RollingText options={metrics} active={active} />
            </span>
            <span className="text-fog hidden whitespace-nowrap min-[380px]:block">
              Last 24 hours
            </span>
          </div>
          <TrafficChart points={service.points} />
          <LogStream active={inView} logs={service.logs} />
        </div>
      </div>
    </ArtWindow>
  );
}
