import { cleanup, render, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { SceneCanvas } from '#/components/design/scene-canvas';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it('hides the artwork when its scene cannot be loaded', async () => {
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => {},
    removeEventListener: () => {},
  }));
  vi.stubGlobal(
    'IntersectionObserver',
    class {
      constructor(private report: (entries: { isIntersecting: boolean }[]) => void) {}
      observe() {
        this.report([{ isIntersecting: true }]);
      }
      disconnect() {}
    }
  );
  const loadScene = () => Promise.reject(new Error('offline'));
  const { container } = render(<SceneCanvas loadScene={loadScene} className="" />);
  await waitFor(() => expect(container.querySelector('canvas')?.hidden).toBe(true));
});
