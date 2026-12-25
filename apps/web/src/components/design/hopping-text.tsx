import { useInView } from '#/hooks/use-in-view';

interface Props {
  text: string;
  delay?: number;
}

export function HoppingText({ text, delay = 0 }: Props) {
  const [ref, visible] = useInView<HTMLSpanElement>({ once: true });
  return (
    <span ref={ref} className="block">
      <span className="sr-only">{text} </span>
      <span aria-hidden="true" className="whitespace-pre">
        {[...text].map((letter, index) => (
          <span
            key={index}
            className={`inline-block ${visible ? 'animate-pop' : 'opacity-0'}`}
            style={{ animationDelay: `${delay + index * 28}ms` }}
          >
            <span className="hop-letter">{letter}</span>
          </span>
        ))}
      </span>
    </span>
  );
}
