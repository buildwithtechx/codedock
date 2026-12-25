interface Props {
  name: string;
  index: number;
  active: boolean;
}

const baseline = 540;
const gap = 88;
const depth = 14;

export function LayerPlate({ name, index, active }: Props) {
  const y = baseline - index * gap;
  const edge = active ? 'stroke-iris' : 'stroke-white/16';
  return (
    <g>
      <path
        d={`M90 ${y}L320 ${y + 100}L550 ${y}v${depth}L320 ${y + 100 + depth}L90 ${y + depth}z`}
        className={`fill-[#0d0e0f] transition-[stroke] duration-700 ${edge}`}
      />
      <path
        d={`M320 ${y - 100}L550 ${y}L320 ${y + 100}L90 ${y}z`}
        className={`transition-[stroke,fill] duration-700 ${edge} ${active ? 'fill-[#1b1a2b]' : 'fill-panel'}`}
      />
      <path d={`M550 ${y}H574`} className={`transition-[stroke] duration-700 ${edge}`} />
      <text
        x="586"
        y={y + 6}
        fontSize="17"
        className={`font-inter font-[510] transition-[fill] duration-700 ${active ? 'fill-snow' : 'fill-haze'}`}
      >
        {name}
      </text>
    </g>
  );
}
