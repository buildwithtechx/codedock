import { Server } from 'lucide-react';
import { Reveal } from '#/components/design/reveal';
import { StatusMark } from '#/components/design/status-mark';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { servers } from './fleet-servers';

const columns =
  'grid grid-cols-[1fr_auto] items-center gap-6 md:grid-cols-[1.4fr_1fr_1fr_1.4fr_130px]';
const totalSteps = servers.length * 3;

export function ServerInventory() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(totalSteps, 1100, inView);
  const checking = step % servers.length;
  const sample = Math.floor(step / servers.length);

  return (
    <Reveal delay={250}>
      <WindowFrame className="px-6 pt-5 pb-2 md:px-8">
        <div ref={ref} aria-hidden="true">
          <div className={`${columns} text-fog pb-4 text-[13px]`}>
            <span>Server</span>
            <span className="max-md:hidden">Address</span>
            <span className="max-md:hidden">Services</span>
            <span className="max-md:hidden">CPU</span>
            <span>Health</span>
          </div>
          {servers.map(({ name, address, services, load }, index) => (
            <div key={name} className={`${columns} h-16 border-t border-white/6`}>
              <span className="text-snow flex items-center gap-3">
                <Server strokeWidth={1.6} className="text-fog size-4.5" />
                {name}
              </span>
              <span className="font-code text-fog text-[13px] max-md:hidden">{address}</span>
              <span className="text-fog max-md:hidden">{services}</span>
              <span className="flex items-center gap-4 max-md:hidden">
                <span className="h-1 flex-1 overflow-hidden rounded-full bg-white/8">
                  <span
                    className="bg-iris ease-glide block h-full origin-left rounded-full transition-transform duration-1000"
                    style={{ transform: `scaleX(${load[sample] / 100})` }}
                  />
                </span>
                <span className="text-fog w-9 text-[13px] tabular-nums">{load[sample]}%</span>
              </span>
              <span className="flex items-center gap-2.5 text-[13px]">
                <StatusMark status={index === checking ? 'running' : 'done'} />
                {index === checking ? 'Checking' : 'Healthy'}
              </span>
            </div>
          ))}
        </div>
      </WindowFrame>
    </Reveal>
  );
}
