interface Props {
  options: string[];
  active: number;
  align?: 'start' | 'center' | 'end';
}

const alignments = {
  start: 'justify-items-start',
  center: 'justify-items-center',
  end: 'justify-items-end',
};

function position(index: number, active: number) {
  if (index === active) return '';
  return index < active ? '-translate-y-full opacity-0' : 'translate-y-full opacity-0';
}

export function RollingText({ options, active, align = 'start' }: Props) {
  return (
    <span className={`inline-grid overflow-hidden ${alignments[align]}`}>
      {options.map((option, index) => (
        <span
          key={option}
          aria-hidden={index !== active}
          className={`ease-glide col-start-1 row-start-1 whitespace-nowrap transition-[transform,opacity] duration-600 ${position(index, active)}`}
        >
          {option}
        </span>
      ))}
    </span>
  );
}
