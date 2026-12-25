import { useScrollProgress } from '#/hooks/use-scroll-progress';

interface Props {
  title: string;
  body: string;
}

export function Principle({ title, body }: Props) {
  const ref = useScrollProgress<HTMLElement>();
  const words = body.split(' ');
  const pace = words.length * 1.25;

  return (
    <section
      ref={ref}
      className="grid gap-x-16 gap-y-5 border-t border-white/8 px-2 py-16 md:px-8 md:py-28 lg:grid-cols-[1fr_2.2fr]"
    >
      <h2 className="text-fog text-[17px] leading-7">{title}</h2>
      <p className="text-snow text-[clamp(24px,2.9vw,40px)] leading-[1.22] font-[510] tracking-[-0.02em] text-pretty">
        {words.map((word, index) => (
          <span
            key={index}
            style={{ opacity: `clamp(0.2, calc(var(--progress, 1) * ${pace} - ${index}), 1)` }}
          >
            {word}{' '}
          </span>
        ))}
      </p>
    </section>
  );
}
