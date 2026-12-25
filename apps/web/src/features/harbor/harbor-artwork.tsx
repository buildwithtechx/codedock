import { useEffect, useRef } from 'react';
import { useReducedMotion } from '#/hooks/use-reduced-motion';

const loadMargin = '500px';

export function HarborArtwork() {
  const ref = useRef<HTMLCanvasElement>(null);
  const reducedMotion = useReducedMotion();

  useEffect(() => {
    const canvas = ref.current;
    if (!canvas) return;
    let release = () => {};
    let cancelled = false;

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry.isIntersecting) return;
        observer.disconnect();
        import('./run-harbor').then(({ runHarbor }) => {
          if (!cancelled) release = runHarbor(canvas, !reducedMotion);
        });
      },
      { rootMargin: loadMargin }
    );
    observer.observe(canvas);
    return () => {
      cancelled = true;
      observer.disconnect();
      release();
    };
  }, [reducedMotion]);

  return (
    <div aria-hidden="true">
      <canvas ref={ref} className="block aspect-[100/29] w-full" />
    </div>
  );
}
