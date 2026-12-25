import { Rocket } from 'lucide-react';
import type { CSSProperties } from 'react';

const colors = ['bg-iris', 'bg-live', 'bg-snow', 'bg-[#c9f26b]'];

const sparks = Array.from({ length: 14 }, (_, index) => {
  const angle = (index / 14) * Math.PI * 2;
  const distance = index % 2 === 0 ? 74 : 48;
  return {
    color: colors[index % colors.length],
    style: {
      '--spark-x': `${Math.round(Math.cos(angle) * distance)}px`,
      '--spark-y': `${Math.round(Math.sin(angle) * distance)}px`,
    } as CSSProperties,
  };
});

export function LaunchBurst({ launches }: { launches: number }) {
  if (launches === 0) return null;
  return (
    <span
      key={launches}
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 grid place-items-center motion-reduce:hidden"
    >
      <Rocket className="animate-liftoff fill-iris/30 text-snow absolute size-6" />
      {sparks.map((spark, index) => (
        <span
          key={index}
          className={`animate-spark absolute size-1.5 rounded-[2px] ${spark.color}`}
          style={spark.style}
        />
      ))}
    </span>
  );
}
