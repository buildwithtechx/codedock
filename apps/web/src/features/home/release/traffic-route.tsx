interface Props {
  routed: boolean;
  stopped: boolean;
}

const previousPath = 'M76 42C124 42 124 17 172 17';
const nextPath = 'M76 42C124 42 124 67 172 67';
const requestDelays = ['0ms', '-600ms', '-1200ms'];

const versionStyles =
  'absolute right-0 left-[178px] flex h-[34px] items-center gap-1.5 rounded-lg px-2 sm:right-auto sm:w-[132px] sm:gap-2 sm:px-3 ring-1 ring-inset transition-colors duration-700';

export function TrafficRoute({ routed, stopped }: Props) {
  const activePath = routed ? nextPath : previousPath;
  return (
    <div aria-hidden="true" className="relative mx-5 h-[84px] text-[13px] max-[380px]:mx-3">
      <span className="text-mist absolute top-[26px] left-0 grid h-8 w-[70px] place-items-center rounded-lg bg-white/6">
        Traffic
      </span>
      <svg viewBox="0 0 320 84" fill="none" className="absolute inset-0 h-[84px] w-[320px]">
        <path
          d={previousPath}
          className={`transition-[stroke] duration-700 ${routed ? 'stroke-white/8' : 'stroke-white/25'}`}
        />
        <path
          d={nextPath}
          className={`transition-[stroke] duration-700 ${routed ? 'stroke-live/50' : 'stroke-white/8'}`}
        />
      </svg>
      <span key={activePath} className="animate-fade absolute inset-0">
        {requestDelays.map((animationDelay) => (
          <span
            key={animationDelay}
            className={`animate-request absolute top-0 left-0 size-[5px] rounded-full motion-reduce:hidden ${routed ? 'bg-live' : 'bg-snow'}`}
            style={{ offsetPath: `path('${activePath}')`, animationDelay }}
          />
        ))}
      </span>
      <span
        className={`${versionStyles} top-0 ${routed ? 'ring-white/8' : 'ring-white/25'} ${stopped ? 'text-haze' : 'text-mist'}`}
      >
        <span
          className={`size-1.5 rounded-full transition-colors duration-700 ${stopped ? 'bg-white/20' : 'bg-live'}`}
        />
        Previous
      </span>
      <span
        className={`${versionStyles} top-[50px] ${routed ? 'bg-live/8 text-snow ring-live/40' : 'text-mist ring-white/8'}`}
      >
        <span
          className={`size-1.5 rounded-full transition-colors duration-700 ${routed ? 'bg-live' : 'bg-white/20'}`}
        />
        New
      </span>
    </div>
  );
}
