import { RollingText } from '#/components/design/rolling-text';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const environments = ['Staging', 'Production'];
const variables = [
  { name: 'BRANCH', values: ['develop', 'main'] },
  { name: 'DOMAIN', values: ['staging.example.com', 'shop.example.com'] },
  { name: 'LOG_LEVEL', values: ['debug', 'info'] },
  { name: 'DATABASE_URL', values: ['••••••••', '•••••••• '] },
];

export function EnvironmentWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const active = useSequence(environments.length, 3400, inView);

  return (
    <WindowFrame className="p-6">
      <div ref={ref}>
        <div className="relative grid grid-cols-2 rounded-lg bg-white/3 text-center">
          <span
            className={`ease-glide absolute inset-y-0 left-0 w-1/2 rounded-lg bg-white/8 transition-transform duration-700 ${active === 1 ? 'translate-x-full' : ''}`}
          />
          {environments.map((environment, index) => (
            <span
              key={environment}
              className={`relative py-2.5 transition-colors duration-500 ${index === active ? 'text-snow' : 'text-fog'}`}
            >
              {environment}
            </span>
          ))}
        </div>
        <dl className="font-code mt-4 text-[13px]">
          {variables.map(({ name, values }) => (
            <div
              key={name}
              className="flex justify-between gap-4 border-t border-white/6 py-4 first:border-t-0"
            >
              <dt className="text-fog">{name}</dt>
              <dd>
                <RollingText options={values} active={active} align="end" />
              </dd>
            </div>
          ))}
        </dl>
      </div>
    </WindowFrame>
  );
}
