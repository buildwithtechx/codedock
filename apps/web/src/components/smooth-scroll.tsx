import { useRouter } from '@tanstack/react-router';
import 'lenis/dist/lenis.css';
import { useEffect } from 'react';
import { useReducedMotion } from '../hooks/use-reduced-motion';

export function SmoothScroll() {
  const router = useRouter();
  const reducedMotion = useReducedMotion();

  useEffect(() => {
    if (reducedMotion || !window.matchMedia('(pointer: fine)').matches) return;
    let release = () => {};
    let cancelled = false;

    import('lenis').then(({ default: Lenis }) => {
      if (cancelled) return;
      const lenis = new Lenis({ autoRaf: true, anchors: true, lerp: 0.1 });
      const unsubscribe = router.subscribe('onBeforeLoad', () => {
        lenis.stop();
        lenis.start();
      });
      release = () => {
        unsubscribe();
        lenis.destroy();
      };
    });

    return () => {
      cancelled = true;
      release();
    };
  }, [reducedMotion, router]);

  return null;
}
