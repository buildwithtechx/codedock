import { Check, LoaderCircle } from 'lucide-react';

export type Status = 'waiting' | 'running' | 'done';

export function StatusMark({ status }: { status: Status }) {
  const visibility = (own: Status) => (own === status ? '' : 'opacity-0');
  return (
    <span aria-hidden="true" className="relative grid size-4 shrink-0 place-items-center">
      <span
        className={`absolute size-1.5 rounded-full bg-white/20 transition-opacity duration-500 ${visibility('waiting')}`}
      />
      <LoaderCircle
        className={`text-iris absolute size-4 transition-opacity duration-500 ${status === 'running' ? 'animate-spin' : 'opacity-0'}`}
      />
      <Check
        className={`text-live absolute size-4 transition-opacity duration-500 ${visibility('done')}`}
      />
    </span>
  );
}
