import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { type Status, StatusMark } from './status-mark';
import { WindowFrame } from './window-frame';

interface Props {
  title: string;
  items: { name: string; detail?: string }[];
}

const restingSteps = 4;
const statusLabels = { waiting: 'Waiting', running: 'In progress', done: 'Done' };

function statusAt(index: number, step: number): Status {
  if (step > index) return 'done';
  return step === index ? 'running' : 'waiting';
}

export function ProgressChecklist({ title, items }: Props) {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(items.length + restingSteps, 1400, inView);

  return (
    <WindowFrame className="px-6 pt-5 pb-2">
      <div ref={ref}>
        <p className="pb-4 font-[510]">{title}</p>
        <ul>
          {items.map(({ name, detail }, index) => {
            const status = statusAt(index, step);
            return (
              <li
                key={name}
                className="flex min-h-[56px] items-center gap-3.5 border-t border-white/6 py-3"
              >
                <StatusMark status={status} />
                <span
                  className={`flex-1 leading-5 transition-colors duration-500 ${status === 'waiting' ? 'text-haze' : ''}`}
                >
                  {name}
                  <span className="sr-only">: {statusLabels[status]}</span>
                </span>
                {detail && <span className="font-code text-fog text-[13px]">{detail}</span>}
              </li>
            );
          })}
        </ul>
      </div>
    </WindowFrame>
  );
}
