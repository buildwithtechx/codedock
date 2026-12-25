import { ArtWindow } from '#/components/design/art-window';
import { RollingText } from '#/components/design/rolling-text';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { TrafficRoute } from './traffic-route';

const rows = [
  { name: 'storefront:9f2c1ab', states: ['starting', 'healthy', 'serving'], changes: [2, 3] },
  { name: 'GET /health', states: ['waiting', 'checking', '200'], changes: [1, 2] },
  { name: 'route shop.example.com', states: ['4be07d3', '9f2c1ab'], changes: [3] },
  { name: 'storefront:4be07d3', states: ['serving', 'draining', 'stopped'], changes: [3, 4] },
];

const routedStep = 3;
const stoppedStep = 4;
const totalSteps = 7;

export function CutoverWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(totalSteps, 1300, inView);

  return (
    <ArtWindow className="h-[390px] w-[580px] max-w-[calc(100%-40px)] md:top-16 md:max-w-[calc(100%-90px)]">
      <div ref={ref}>
        <div className="text-mist px-5 pt-4.5 pb-4">
          <p className="text-lg font-[510]">Release 9f2c1ab</p>
          <p className="text-fog mt-0.5">Traffic moves once the new container is healthy</p>
        </div>
        <TrafficRoute routed={step >= routedStep} stopped={step >= stoppedStep} />
        <ul className="font-code mt-4 text-[13px] leading-8">
          {rows.map(({ name, states, changes }) => {
            const state = changes.filter((change) => step >= change).length;
            const changed = changes.includes(step);
            return (
              <li
                key={name}
                className={`flex justify-between px-5 transition-colors duration-700 ${changed ? 'bg-live/7' : ''}`}
              >
                <span className="text-mist">{name}</span>
                <span className="text-fog">
                  <RollingText options={states} active={state} align="end" />
                </span>
              </li>
            );
          })}
        </ul>
      </div>
    </ArtWindow>
  );
}
