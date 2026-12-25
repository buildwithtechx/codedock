import { GitPullRequest, LoaderCircle } from 'lucide-react';
import { ArtWindow } from '#/components/design/art-window';
import { CodedockMark } from '#/components/icons/codedock-mark';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const pullRequests = [
  { number: 42, title: 'Add checkout page' },
  { number: 41, title: 'Compress product images' },
  { number: 39, title: 'Update pricing table' },
  { number: 38, title: 'Migrate session store' },
];

const readyDelay = 2;
const restingSteps = 5;

export function PreviewWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(pullRequests.length + readyDelay + restingSteps, 750, inView);

  return (
    <ArtWindow className="h-[360px] w-[600px] max-w-[calc(100%-40px)] px-6 py-4.5 md:top-16 md:max-w-[calc(100%-90px)]">
      <div ref={ref}>
        <p className="text-mist flex items-center gap-[9px] pb-3.5 font-[510]">
          <CodedockMark className="size-4" />
          Preview environments
        </p>
        <ul>
          {pullRequests.map(({ number, title }, index) => {
            const opened = step >= index;
            const ready = step >= index + readyDelay;
            return (
              <li
                key={number}
                className={`ease-spring flex h-[46px] items-center gap-3 border-t border-white/5 transition-all duration-700 ${opened ? '' : 'translate-y-4 opacity-0'}`}
              >
                <GitPullRequest
                  className={`size-[15px] shrink-0 transition-colors duration-500 ${ready ? 'text-live' : 'text-fog'}`}
                />
                <span className="text-mist min-w-0 flex-1 truncate">
                  {title} <span className="text-haze">#{number}</span>
                </span>
                <span className="font-code text-fog hidden text-[13px] md:block">
                  {ready ? (
                    <span className="animate-line-in inline-block">pr-{number}.example.com</span>
                  ) : (
                    <span className="flex items-center gap-2">
                      <LoaderCircle className="size-3.5 animate-spin" />
                      Building
                    </span>
                  )}
                </span>
              </li>
            );
          })}
        </ul>
      </div>
    </ArtWindow>
  );
}
