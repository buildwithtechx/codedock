import { ArrowUp, GitBranch, Server } from 'lucide-react';
import { Pill } from '#/components/design/pill';
import { RollingText } from '#/components/design/rolling-text';
import { type DeploymentState, deployCommand, stages } from './deployment-demo';
import { LaunchBurst } from './launch-burst';
import { StageStatus } from './stage-status';

interface Props {
  state: DeploymentState;
  working: boolean;
  onDeploy: () => void;
}

export function DeployPanel({ state, working, onDeploy }: Props) {
  return (
    <div className="panel-parallax absolute -inset-x-1.5 bottom-[60px] md:inset-x-auto md:top-[216px] md:right-0 md:bottom-auto md:w-[min(702px,100%)] xl:-right-8">
      <div className="animate-pop relative rounded-[21px] bg-[#131415] px-1.5 pt-3 pb-1.5 shadow-[0_12px_32px_#08090a] ring-1 ring-white/8 [animation-delay:1150ms] ring-inset">
        <div className="flex items-center gap-1.5 px-1.5 pb-2 text-[13px]">
          <Pill active>Deploy</Pill>
          <Pill>Build logs</Pill>
          <Pill className="max-md:hidden">Health</Pill>
          <span aria-hidden="true" className="text-fog ml-auto pr-1.5">
            <RollingText
              options={['Deploying storefront', 'storefront is live']}
              active={working ? 0 : 1}
              align="end"
            />
          </span>
        </div>
        <div className="bg-raised flex min-h-[174px] flex-col justify-between gap-4.5 rounded-[15px] p-5 ring-1 ring-white/8 ring-inset">
          <div className="font-code text-mist text-sm whitespace-nowrap">
            <span className="text-haze">$</span> {deployCommand.slice(0, state.typed)}
            <span className="animate-caret bg-snow ml-0.5 inline-block h-[17px] w-px align-[-3px]" />
          </div>
          <ul className="grid grid-cols-5 gap-2 md:gap-3">
            {stages.map((stage, index) => (
              <StageStatus
                key={stage.name}
                name={stage.name}
                time={stage.time}
                status={index < state.step ? 'done' : statusAhead(state, index)}
              />
            ))}
          </ul>
          <div className="text-mist flex items-center gap-4.5 text-[13px]">
            <span className="flex items-center gap-[7px]">
              <GitBranch className="text-fog size-3.5" />
              acme/storefront
            </span>
            <span className="hidden items-center gap-[7px] md:flex">
              <Server className="text-fog size-3.5" />
              fra-1
            </span>
            <span className="relative ml-auto">
              <LaunchBurst launches={state.launches} />
              <button
                type="button"
                onClick={onDeploy}
                aria-label="Run the example deployment"
                className="group/send text-night ease-spring focus-visible:outline-iris relative grid size-8 place-items-center rounded-full bg-[#e5e5e6] transition duration-500 hover:scale-115 hover:bg-white focus-visible:outline-2 active:scale-85 active:duration-100"
              >
                <ArrowUp className="ease-spring size-4 transition-transform duration-500 group-hover/send:-translate-y-0.5" />
              </button>
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}

function statusAhead(state: DeploymentState, index: number) {
  return state.phase === 'running' && index === state.step ? 'active' : 'waiting';
}
