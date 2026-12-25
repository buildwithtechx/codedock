interface Props {
  name: string;
  time: string;
  status: 'waiting' | 'active' | 'done';
}

const bars = {
  waiting: 'scale-x-0 bg-iris duration-300',
  active: 'scale-x-100 bg-iris duration-[850ms] ease-linear',
  done: 'scale-x-100 bg-live duration-500',
};

export function StageStatus({ name, time, status }: Props) {
  return (
    <li>
      <span aria-hidden="true" className="block h-0.5 overflow-hidden rounded-full bg-white/8">
        <span
          className={`block h-full origin-left rounded-full transition-[transform,background-color] ${bars[status]}`}
        />
      </span>
      <span className="mt-2.5 flex items-baseline justify-between gap-1 text-xs md:text-[13px]">
        <span
          className={`transition-colors duration-500 ${status === 'waiting' ? 'text-haze' : 'text-snow'}`}
        >
          {name}
        </span>
        <span
          className={`font-code text-haze hidden text-xs tabular-nums transition-opacity duration-500 md:block ${status === 'done' ? '' : 'invisible opacity-0'}`}
        >
          {time}
        </span>
      </span>
    </li>
  );
}
