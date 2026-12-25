import { Clock } from 'lucide-react';
import { Pill } from '#/components/design/pill';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const releases = [
  { message: 'Speed up uploads', image: 'storefront:4be07d3' },
  { message: 'Update pricing', image: 'storefront:1a88e5c' },
  { message: 'Add order emails', image: 'storefront:e31b96a' },
];

const positions = [
  'z-30 bg-[#131415]',
  'z-20 -translate-x-[9px] -rotate-3 bg-[#0f1011]',
  'z-10 -translate-x-[18px] -rotate-6 bg-[#0c0d0e]',
];

const backPosition = releases.length - 1;

export function ReleaseDeck() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(releases.length, 3200, inView);

  return (
    <div
      ref={ref}
      className="ease-glide absolute top-[62px] left-16 h-[300px] w-[min(270px,calc(100%-84px))] transition-transform duration-700 group-hover/cell:-translate-y-1.5 md:left-[104px]"
    >
      {releases.map(({ message, image }, index) => {
        const position = (index - step + releases.length) % releases.length;
        return (
          <div
            key={image}
            className={`text-fog ease-glide absolute inset-0 origin-bottom-left rounded-xl p-6 text-sm ring-1 ring-white/7 transition-[transform,background-color] duration-900 ring-inset ${positions[position]} ${position === backPosition ? 'animate-shuffle' : ''}`}
          >
            <span className="flex items-center gap-2">
              <Clock className="size-[15px]" />
              Previous release
            </span>
            <p className="text-mist mt-4.5 text-[17px] font-[510]">{message}</p>
            <p className="font-code mt-1 text-[13px]">{image}</p>
            <p className="mt-5.5">
              Image retained
              <br />
              Ready to restore
            </p>
            <Pill active className="mt-4.5">
              Roll back
            </Pill>
          </div>
        );
      })}
    </div>
  );
}
