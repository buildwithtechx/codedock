interface Props {
  turns: number;
}

export function TickingClock({ turns }: Props) {
  return (
    <span
      aria-hidden="true"
      className="text-mist grid size-9 place-items-center rounded-[9px] bg-white/7"
    >
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
        className="size-5"
      >
        <circle cx="12" cy="12" r="9" />
        <path
          d="M12 12V6.5"
          className="ease-glide origin-center transition-transform duration-1200"
          style={{ transform: `rotate(${turns * 360}deg)` }}
        />
        <path
          d="M12 12h3.5"
          className="ease-glide origin-center transition-transform duration-1200"
          style={{ transform: `rotate(${turns * 60}deg)` }}
        />
      </svg>
    </span>
  );
}
