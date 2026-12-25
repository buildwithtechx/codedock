import { useEffect, useRef } from 'react';
import { useInView } from '#/hooks/use-in-view';
import { useReducedMotion } from '#/hooks/use-reduced-motion';

const reach = 46;

export function CuriousMark() {
  const [frameRef, inView] = useInView<HTMLDivElement>();
  const pupilRef = useRef<HTMLDivElement>(null);
  const reducedMotion = useReducedMotion();

  useEffect(() => {
    if (!inView || reducedMotion) return;
    const follow = ({ clientX, clientY }: PointerEvent) => {
      const pupil = pupilRef.current;
      const frame = frameRef.current;
      if (!pupil || !frame) return;
      const bounds = frame.getBoundingClientRect();
      const x = clientX - (bounds.left + bounds.width / 2);
      const y = clientY - (bounds.top + bounds.height / 2);
      const pull = reach / Math.max(Math.hypot(x, y), 120);
      pupil.style.transform = `translate(${x * pull}px, ${y * pull * 0.7}px)`;
    };
    window.addEventListener('pointermove', follow, { passive: true });
    return () => window.removeEventListener('pointermove', follow);
  }, [frameRef, inView, reducedMotion]);

  return (
    <div
      ref={frameRef}
      data-visible={inView}
      aria-hidden="true"
      className="absolute -top-[120px] -right-[330px] size-[620px] text-[#f5f4ff] md:-top-[70px] md:-right-[150px]"
    >
      <svg
        viewBox="0 0 64 64"
        fill="none"
        stroke="currentColor"
        strokeWidth="7"
        strokeLinecap="round"
      >
        <path
          className="draw"
          pathLength="1"
          d="M14 18h23a13 13 0 0 1 13 13v2a13 13 0 0 1-13 13H28"
        />
        <path
          className="draw"
          pathLength="1"
          d="M50 46H27a13 13 0 0 1-13-13v-2a13 13 0 0 1 13-13h9"
        />
      </svg>
      <div
        ref={pupilRef}
        className="absolute top-[44.5%] left-[41.4%] h-[10.9%] w-[17.2%] transition-transform duration-300 ease-out"
      >
        <div className="animate-blink size-full rounded-full bg-current" />
      </div>
    </div>
  );
}
