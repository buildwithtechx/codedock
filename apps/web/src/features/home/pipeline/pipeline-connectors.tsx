const routes = [
  'M40 24V152',
  'M392 24V78Q392 88 382 88H50Q40 88 40 98V152',
  'M744 24V78Q744 88 734 88H50Q40 88 40 98V152',
  'M1096 24V78Q1096 88 1086 88H50Q40 88 40 98V152',
];

const arrowheads = 'M40 19l-3 6h6zM392 19l-3 6h6zM744 19l-3 6h6zM1096 19l-3 6h6zM40 157l-3-6h6z';

interface Props {
  active: number;
  visible: boolean;
}

export function PipelineConnectors({ active, visible }: Props) {
  return (
    <svg
      viewBox="0 0 1344 176"
      fill="none"
      data-visible={visible}
      aria-hidden="true"
      className="hidden w-full lg:block"
    >
      {routes.map((route) => (
        <path key={route} d={route} pathLength="1" className="draw stroke-[#2e3035]" />
      ))}
      <path d={arrowheads} className="fill-haze" />
      <path
        key={active}
        d={routes[active]}
        pathLength="1"
        strokeWidth="1.5"
        className="animate-trace stroke-iris motion-reduce:hidden"
      />
    </svg>
  );
}
