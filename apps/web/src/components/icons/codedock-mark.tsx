interface Props {
  className?: string;
  pupilClassName?: string;
}

export function CodedockMark({ className = 'size-6', pupilClassName = 'animate-blink' }: Props) {
  return (
    <svg
      viewBox="0 0 64 64"
      fill="none"
      stroke="currentColor"
      strokeWidth="7"
      strokeLinecap="round"
      className={`shrink-0 ${className}`}
      aria-hidden="true"
    >
      <path d="M14 18h23a13 13 0 0 1 13 13v2a13 13 0 0 1-13 13H28" />
      <path d="M50 46H27a13 13 0 0 1-13-13v-2a13 13 0 0 1 13-13h9" />
      <g className={`origin-center [transform-box:fill-box] ${pupilClassName}`}>
        <path d="M30 32h4" />
      </g>
    </svg>
  );
}
