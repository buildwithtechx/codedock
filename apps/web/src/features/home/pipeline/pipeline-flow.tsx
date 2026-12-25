import { Box, GitBranch, Globe, Rocket } from 'lucide-react';
import { Fragment } from 'react';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { PipelineArrow } from './pipeline-arrow';
import { PipelineConnectors } from './pipeline-connectors';

const steps = [
  { name: 'Connect', icon: GitBranch },
  { name: 'Build', icon: Box },
  { name: 'Release', icon: Rocket },
  { name: 'Expose', icon: Globe },
];

export function PipelineFlow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const active = useSequence(steps.length, 2400, inView);

  return (
    <div ref={ref} className="mt-11 mb-3.5 lg:mt-20 lg:mb-0">
      <ol className="grid grid-cols-2 items-center gap-2.5 lg:flex lg:justify-between lg:gap-4">
        {steps.map(({ name, icon: Icon }, index) => (
          <Fragment key={name}>
            {index > 0 && (
              <li aria-hidden="true" className="hidden w-6 shrink-0 lg:block">
                <PipelineArrow filled={active === index} />
              </li>
            )}
            <li
              className={`flex h-16 items-center gap-3.5 rounded-lg px-4.5 text-[15px] font-[510] ring-1 transition-colors duration-600 ring-inset lg:w-72 lg:px-7 ${active === index ? 'bg-iris/8 text-snow ring-iris/50 delay-200' : 'text-mist ring-white/8'}`}
            >
              <Icon
                className={`ease-spring size-[18px] transition-all duration-600 ${active === index ? 'text-iris scale-115 delay-200' : 'text-fog'}`}
              />
              {name}
            </li>
          </Fragment>
        ))}
      </ol>
      <PipelineConnectors active={active} visible={inView} />
    </div>
  );
}
