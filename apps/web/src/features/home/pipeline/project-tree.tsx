import type { AppLogoName } from '#/components/design/app-logo-names';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';
import { NodeIcon } from './node-icon';

interface TreeNode {
  id: string;
  label: string;
  depth: 0 | 1 | 2;
  logo?: AppLogoName;
}

const nodes: TreeNode[] = [
  { id: 'organization', label: 'Acme', depth: 0 },
  { id: 'production', label: 'Production', depth: 1 },
  { id: 'production-storefront', label: 'storefront', depth: 2, logo: 'next' },
  { id: 'production-api', label: 'api', depth: 2, logo: 'go' },
  { id: 'production-postgres', label: 'postgres', depth: 2, logo: 'postgres' },
  { id: 'staging', label: 'Staging', depth: 1 },
  { id: 'staging-storefront', label: 'storefront', depth: 2, logo: 'next' },
];

export function ProjectTree() {
  const [ref, inView] = useInView<HTMLUListElement>();
  const active = useSequence(nodes.length, 900, inView);

  return (
    <ul ref={ref} data-visible={inView} className="text-mist pt-[50px] pl-10 text-sm md:pl-14">
      {nodes.map(({ id, label, depth, logo }, index) => (
        <li
          key={id}
          className="reveal"
          style={{ paddingLeft: depth * 26, transitionDelay: inView ? `${index * 80}ms` : '0ms' }}
        >
          <span
            className={`ease-spring flex h-[37px] w-fit items-center gap-2.5 rounded-lg px-2.5 transition-all duration-500 ${index === active ? 'text-snow translate-x-1.5 bg-white/6' : ''}`}
          >
            <NodeIcon depth={depth} logo={logo} />
            {label}
            <span
              className={`bg-live ease-spring size-1.5 rounded-full transition-all duration-500 ${logo && index === active ? 'scale-100' : 'scale-0'}`}
            />
          </span>
        </li>
      ))}
    </ul>
  );
}
