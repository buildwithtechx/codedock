import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const containers: { name: string; logo: AppLogoName; cpu: number[]; memory: number[] }[] = [
  { name: 'storefront', logo: 'next', cpu: [34, 52, 41], memory: [48, 51, 50] },
  { name: 'api', logo: 'go', cpu: [18, 24, 31], memory: [22, 22, 24] },
  { name: 'worker', logo: 'python', cpu: [62, 38, 55], memory: [57, 49, 54] },
  { name: 'postgres', logo: 'postgres', cpu: [12, 16, 14], memory: [66, 66, 67] },
  { name: 'redis', logo: 'redis', cpu: [6, 9, 7], memory: [28, 31, 30] },
];
const columns = 'grid grid-cols-[1.2fr_1fr_1fr] items-center gap-4 sm:gap-6';

export function ResourceTable() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const sample = useSequence(3, 2600, inView);

  return (
    <WindowFrame className="px-6 pt-5 pb-2">
      <div ref={ref}>
        <div className={`${columns} text-fog pb-4 text-[13px]`}>
          <span>Container</span>
          <span>CPU</span>
          <span>Memory</span>
        </div>
        {containers.map(({ name, logo, cpu, memory }) => (
          <div key={name} className={`${columns} h-14 border-t border-white/6`}>
            <span className="flex items-center gap-2.5">
              <AppLogo name={logo} />
              {name}
            </span>
            {[cpu, memory].map((values, index) => (
              <span
                key={index === 0 ? 'cpu' : 'memory'}
                className="flex items-center gap-1.5 sm:gap-3"
              >
                <span className="h-1 flex-1 overflow-hidden rounded-full bg-white/8">
                  <span
                    className="bg-iris ease-glide block h-full origin-left rounded-full transition-transform duration-1000"
                    style={{ transform: `scaleX(${values[sample] / 100})` }}
                  />
                </span>
                <span className="text-fog w-8 text-right text-[13px] tabular-nums">
                  {values[sample]}%
                </span>
              </span>
            ))}
          </div>
        ))}
      </div>
    </WindowFrame>
  );
}
