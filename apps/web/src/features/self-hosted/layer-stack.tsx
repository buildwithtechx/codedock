import { LayerPlate } from './layer-plate';

const layers = ['Linux server', 'Docker', 'Traefik', 'Go control plane', 'Dashboard'];

export function LayerStack({ highlighted }: { highlighted: number[] }) {
  return (
    <svg viewBox="80 80 670 590" className="max-h-[calc(100vh-160px)] w-full">
      {layers.map((layer, index) => (
        <LayerPlate key={layer} name={layer} index={index} active={highlighted.includes(index)} />
      ))}
    </svg>
  );
}
