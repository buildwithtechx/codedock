import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { useInView } from '#/hooks/use-in-view';

const stack: { name: string; logo: AppLogoName }[] = [
  { name: 'Next.js', logo: 'next' },
  { name: 'React', logo: 'react' },
  { name: 'Node.js', logo: 'node' },
  { name: 'Go', logo: 'go' },
  { name: 'Python', logo: 'python' },
  { name: 'Laravel', logo: 'laravel' },
  { name: 'Rust', logo: 'rust' },
  { name: 'Docker', logo: 'docker' },
];

export function StackRow() {
  const [ref, visible] = useInView<HTMLUListElement>({ once: true });
  return (
    <section className="mx-auto max-w-[1392px] px-4 pt-16 pb-10 md:px-6 md:pt-24 md:pb-15">
      <p className="font-code text-haze px-2 text-xs uppercase md:px-8">
        Deploys the stack you already use
      </p>
      <ul
        ref={ref}
        className="mt-9 flex flex-wrap justify-center gap-x-7 gap-y-6 px-2 md:px-8 xl:justify-between"
      >
        {stack.map(({ name, logo }, index) => (
          <li
            key={name}
            className={`group text-snow flex items-center gap-2.5 text-[17px] font-[590] tracking-[-0.3px] ${visible ? 'animate-pop' : 'opacity-0'}`}
            style={{ animationDelay: `${index * 70}ms` }}
          >
            <span className="ease-spring transition-transform duration-500 group-hover:-translate-y-1.5 group-hover:scale-115 group-hover:rotate-[-8deg]">
              <AppLogo
                name={logo}
                className="size-6 brightness-[1.7] grayscale transition-[filter] duration-300 group-hover:brightness-100 group-hover:grayscale-0"
              />
            </span>
            {name}
          </li>
        ))}
      </ul>
    </section>
  );
}
