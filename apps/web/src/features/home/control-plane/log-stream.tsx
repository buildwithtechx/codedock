import { useEffect, useState } from 'react';
import { useReducedMotion } from '#/hooks/use-reduced-motion';
import type { LogEntry } from './monitored-services';

interface Props {
  active: boolean;
  logs: LogEntry[];
}

const visibleLines = 4;
const startSeconds = 131;

function timestamp(line: number) {
  const seconds = startSeconds + line;
  const minutes = String(Math.floor(seconds / 60) % 60).padStart(2, '0');
  return `14:${minutes}:${String(seconds % 60).padStart(2, '0')}`;
}

export function LogStream({ active, logs }: Props) {
  const reducedMotion = useReducedMotion();
  const [firstLine, setFirstLine] = useState(0);

  useEffect(() => {
    if (!active || reducedMotion) return;
    const timer = setInterval(() => setFirstLine((current) => current + 1), 1300);
    return () => clearInterval(timer);
  }, [active, reducedMotion]);

  return (
    <div className="font-code text-fog mt-4 h-[104px] overflow-hidden text-[13px] leading-[26px] whitespace-nowrap">
      <div key={firstLine} className="animate-scroll-line -mt-[26px]">
        {Array.from({ length: visibleLines + 1 }, (_, index) => {
          const line = firstLine + index;
          const { event, result } = logs[line % logs.length];
          return (
            <p key={line}>
              {timestamp(line)} <span className="text-mist">{event}</span> {result}
            </p>
          );
        })}
      </div>
    </div>
  );
}
