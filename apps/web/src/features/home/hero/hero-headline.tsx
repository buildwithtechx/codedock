const lines = [
  ['Ship', 'fast.'],
  ['Own', 'your', 'infrastructure.'],
];

export function HeroHeadline() {
  return (
    <h1 className="text-snow text-[clamp(36px,4vw,44px)] leading-none font-[590] tracking-[-0.44px]">
      {lines.map((words, line) => (
        <span key={words[0]} className="block">
          {words.map((word, index) => (
            <span
              key={word}
              className="animate-rise mr-[0.26em] inline-block"
              style={{ animationDelay: `${line * 160 + index * 80}ms` }}
            >
              {word}{' '}
            </span>
          ))}
        </span>
      ))}
    </h1>
  );
}
