import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const services: { name: string; logo: AppLogoName; detail: string }[] = [
  { name: 'storefront', logo: 'next', detail: 'shop.example.com' },
  { name: 'api', logo: 'go', detail: 'api.example.com' },
  { name: 'worker', logo: 'python', detail: 'Background worker' },
  { name: 'cleanup', logo: 'node', detail: 'Scheduled task' },
];

export function ServiceWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const checking = useSequence(services.length + 1, 1500, inView);

  return (
    <WindowFrame className="px-6 pt-5 pb-2">
      <div ref={ref}>
        <p className="pb-4 font-[510]">Production</p>
        {services.map(({ name, logo, detail }, index) => (
          <div key={name} className="flex h-16 items-center gap-3.5 border-t border-white/6">
            <AppLogo name={logo} className="size-5" />
            <div className="flex-1">
              <p>{name}</p>
              <p className="text-fog text-[13px]">{detail}</p>
            </div>
            <span
              className={`flex items-center gap-2 text-[13px] transition-colors duration-500 ${index === checking ? 'text-snow' : 'text-fog'}`}
            >
              <span
                className={`size-1.5 rounded-full transition-colors duration-500 ${index === checking ? 'bg-iris' : 'bg-live'}`}
              />
              {index === checking ? 'Checking' : 'Healthy'}
            </span>
          </div>
        ))}
      </div>
    </WindowFrame>
  );
}
