import { useEffect, useRef } from 'react';
import { useReducedMotion } from '#/hooks/use-reduced-motion';
import type { CreateScene } from '#/lib/run-scene';

const loadMargin = '500px';

interface Props {
  loadScene: () => Promise<CreateScene>;
  className: string;
}

export function SceneCanvas({ loadScene, className }: Props) {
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
        Promise.all([import('#/lib/run-scene'), loadScene()])
          .then(([{ runScene }, createScene]) => {
            if (!cancelled) release = runScene(canvas, createScene, !reducedMotion);
          })
          .catch(() => {
            canvas.hidden = true;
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
  }, [loadScene, reducedMotion]);

  return (
    <div aria-hidden="true" className={className}>
      <canvas ref={ref} className="size-full [&:not([hidden])]:block" />
    </div>
  );
}
