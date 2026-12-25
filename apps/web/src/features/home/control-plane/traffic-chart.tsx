import { chartHeight, chartWidth, linePath } from './chart-path';

export function TrafficChart({ points }: { points: number[] }) {
  const line = linePath(points);
  const latest = points[points.length - 1];

  return (
    <div aria-hidden="true" className="relative mt-4.5 mr-5">
      <svg viewBox={`0 0 ${chartWidth} ${chartHeight}`} fill="none" className="block w-full">
        <path d="M0 50H560M0 105H560M0 160H560" className="stroke-white/5" />
        <g key={line}>
          <path
            d={`${line}V${chartHeight}H0z`}
            className="animate-fade fill-iris/8 [animation-delay:500ms]"
          />
          <path
            d={line}
            pathLength="1"
            strokeWidth="1.6"
            className="animate-plot stroke-mist [stroke-dasharray:1]"
          />
        </g>
      </svg>
      <span
        key={line}
        className="animate-fade bg-live before:bg-live absolute right-0 size-[7px] translate-x-1/2 -translate-y-1/2 rounded-full [animation-delay:1200ms] before:absolute before:inset-0 before:animate-ping before:rounded-full"
        style={{ top: `${(latest / chartHeight) * 100}%` }}
      />
    </div>
  );
}
