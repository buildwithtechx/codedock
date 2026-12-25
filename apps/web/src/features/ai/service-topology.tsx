import { Bot, Database, Globe, HardDrive } from 'lucide-react';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { TopologyNode } from './topology-node';

const routes = [
  'M270 200H480',
  'M700 185C760 185 740 100 800 100',
  'M700 215C760 215 740 300 800 300',
];

export function ServiceTopology() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const active = useSequence(routes.length, 2200, inView);

  return (
    <div
      ref={ref}
      data-visible={inView}
      aria-hidden="true"
      className="relative mx-auto grid max-w-[1070px] gap-3 p-6 sm:grid-cols-2 lg:block lg:h-[400px] lg:p-0"
    >
      <svg
        viewBox="0 0 1070 400"
        fill="none"
        preserveAspectRatio="none"
        className="absolute inset-0 hidden size-full lg:block"
      >
        {routes.map((route) => (
          <path key={route} d={route} pathLength="1" className="draw stroke-white/14" />
        ))}
        <path
          key={`${active}-${inView}`}
          d={routes[active]}
          pathLength="1"
          strokeWidth="1.5"
          className="animate-trace stroke-iris motion-reduce:hidden"
        />
      </svg>
      <TopologyNode
        icon={Globe}
        name="Your application"
        detail="Running"
        active={active === 0}
        className="lg:top-[166px] lg:left-[4.7%]"
      />
      <TopologyNode
        icon={Bot}
        name="Inference runtime"
        detail="ollama:11434"
        active={active === 0}
        className="lg:top-[166px] lg:left-[44.9%]"
      />
      <TopologyNode
        icon={HardDrive}
        name="Model storage"
        detail="Persistent volume"
        active={active === 1}
        className="lg:top-[66px] lg:left-[74.8%]"
      />
      <TopologyNode
        icon={Database}
        name="Vector database"
        detail="qdrant:6333"
        active={active === 2}
        className="lg:top-[266px] lg:left-[74.8%]"
      />
    </div>
  );
}
