import { Cloud } from 'lucide-react';

const clouds = [
  { position: 'right-28 top-[128px]', shape: 'size-24 text-[#d8f98d]' },
  {
    position: 'right-2 top-[196px]',
    shape: 'size-44 text-[#b9e657] [animation-delay:-3s] [animation-duration:10s]',
  },
];

export function DriftingClouds() {
  return (
    <div aria-hidden="true" className="absolute inset-0 hidden md:block">
      {clouds.map(({ position, shape }) => (
        <span
          key={position}
          className={`ease-glide absolute transition-transform duration-900 group-hover/card:-translate-x-5 ${position}`}
        >
          <Cloud strokeWidth={0} className={`animate-float fill-current ${shape}`} />
        </span>
      ))}
    </div>
  );
}
