import type { Release } from './deployment-demo';

interface Props {
  releases: Release[];
  currentSha: string;
  animated: boolean;
  onRestore: (sha: string) => void;
}

export function ReleaseList({ releases, currentSha, animated, onRestore }: Props) {
  return (
    <>
      <h3 className="mt-8 mb-2.5 text-lg font-[590] md:mt-[34px]">Deployments</h3>
      <ul>
        {releases.map(({ message, sha }, index) => {
          const current = sha === currentSha;
          return (
            <li
              key={sha}
              className={`flex h-11 items-center gap-3.5 overflow-hidden border-t border-white/5 text-sm ${animated && index === 0 ? 'animate-row-in' : ''}`}
            >
              <span
                className={`size-2 shrink-0 rounded-full transition-colors duration-500 ${current ? 'bg-live' : 'bg-white/20'}`}
              />
              <span className="min-w-0 flex-1 truncate">{message}</span>
              <span className="font-code text-haze hidden md:inline">{sha}</span>
              {current ? (
                <span className="text-fog w-[72px] text-right">Current</span>
              ) : (
                <button
                  type="button"
                  onClick={() => onRestore(sha)}
                  aria-label={`Restore ${message}`}
                  className="text-mist ease-spring focus-visible:outline-iris h-7 w-[72px] rounded-full bg-white/6 text-[13px] transition duration-500 hover:scale-105 hover:bg-white/12 focus-visible:outline-2 active:scale-90"
                >
                  Restore
                </button>
              )}
            </li>
          );
        })}
      </ul>
    </>
  );
}
