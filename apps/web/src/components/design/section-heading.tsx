import { Reveal } from './reveal';

interface Props {
  title: string;
  detail?: string;
}

export function SectionHeading({ title, detail }: Props) {
  return (
    <h2 className="text-snow px-2 text-[26px] leading-8 font-[590] tracking-[-0.16px] md:px-8 md:text-[32px] md:leading-10">
      <Reveal className="text-balance">{title}</Reveal>
      {detail && (
        <Reveal delay={110} className="text-fog text-balance">
          {detail}
        </Reveal>
      )}
    </h2>
  );
}
