import { GitBranch } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import { Reveal } from '#/components/design/reveal';
import { StatusMark } from '#/components/design/status-mark';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { logLines, stages } from './deployment-script';

const restingSteps = 6;

export function DeploymentWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(logLines.length + restingSteps, 900, inView);
  const complete = step >= logLines.length - 1;
  const activeStage = complete ? stages.length : logLines[step].stage;

  return (
    <Reveal delay={250}>
      <WindowFrame>
        <div ref={ref} aria-hidden="true">
          <div className="flex items-center gap-3 border-b border-white/6 px-6 py-4.5">
            <AppLogo name="next" className="size-5" />
            <span className="text-snow font-[510]">storefront</span>
            <span className="text-fog flex items-center gap-1.5 text-[13px]">
              <GitBranch className="size-3.5" />
              main
            </span>
            <span className="font-code text-fog ml-auto text-[13px]">9f2c1ab</span>
          </div>
          <div className="grid md:grid-cols-[280px_1fr]">
            <ul className="border-white/6 p-6 max-md:border-b md:min-h-[400px] md:border-r">
              {stages.map((stage, index) => (
                <li
                  key={stage}
                  className={`flex h-10 items-center gap-3 transition-colors duration-500 ${index > activeStage ? 'text-haze' : ''}`}
                >
                  <StatusMark
                    status={
                      index < activeStage ? 'done' : index === activeStage ? 'running' : 'waiting'
                    }
                  />
                  {stage}
                </li>
              ))}
            </ul>
            <div className="font-code min-h-[330px] p-6 text-[13px] leading-8">
              {logLines.map(({ text }, index) => (
                <p
                  key={text}
                  className={`ease-glide flex gap-5 transition-[opacity,transform] duration-500 ${step >= index ? '' : 'translate-y-1.5 opacity-0'}`}
                >
                  <span className="text-haze w-4 text-right">{index + 1}</span>
                  {text}
                </p>
              ))}
            </div>
          </div>
        </div>
      </WindowFrame>
    </Reveal>
  );
}
