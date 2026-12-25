import { RollingText } from '#/components/design/rolling-text';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const builders = ['Dockerfile', 'Nixpacks', 'Buildpacks'];
const settings = [
  { label: 'Root directory', values: ['apps/web', 'apps/api', 'services/worker'] },
  { label: 'Build command', values: ['From Dockerfile', 'npm run build', 'Detected'] },
  { label: 'Start command', values: ['From image', 'npm start', 'From Procfile'] },
];
const rowHeight = 44;

export function BuilderWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const active = useSequence(builders.length, 3000, inView);

  return (
    <WindowFrame className="p-6">
      <div ref={ref}>
        <p className="font-[510]">Build settings</p>
        <div className="relative mt-4">
          <span
            className="ease-glide absolute inset-x-0 top-0 h-11 rounded-lg bg-white/6 transition-transform duration-700"
            style={{ transform: `translateY(${active * rowHeight}px)` }}
          />
          {builders.map((builder, index) => (
            <p
              key={builder}
              className={`relative flex h-11 items-center gap-3 px-3.5 transition-colors duration-500 ${index === active ? 'text-snow' : 'text-fog'}`}
            >
              <span
                className={`size-3.5 rounded-full border transition-[border-width,border-color] duration-500 ${index === active ? 'border-iris border-[4px]' : 'border-white/25'}`}
              />
              {builder}
            </p>
          ))}
        </div>
        <dl className="mt-5">
          {settings.map(({ label, values }) => (
            <div key={label} className="flex justify-between border-t border-white/6 py-3.5">
              <dt className="text-fog">{label}</dt>
              <dd className="font-code text-[13px]">
                <RollingText options={values} active={active} align="end" />
              </dd>
            </div>
          ))}
        </dl>
      </div>
    </WindowFrame>
  );
}
