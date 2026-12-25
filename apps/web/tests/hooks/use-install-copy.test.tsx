import { act, cleanup, renderHook } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { useInstallCopy } from '#/hooks/use-install-copy';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it('ignores an earlier copy that finishes after a newer one', async () => {
  let rejectFirst = () => {};
  const first = new Promise<void>((_, reject) => {
    rejectFirst = () => reject(new Error('denied'));
  });
  const writeText = vi.fn().mockReturnValueOnce(first).mockResolvedValueOnce(undefined);
  vi.stubGlobal('navigator', { clipboard: { writeText } });
  const { result } = renderHook(() => useInstallCopy('test'));

  await act(async () => {
    const earlier = result.current.copy();
    await result.current.copy();
    rejectFirst();
    await earlier;
  });

  expect(result.current.status).toBe('copied');
});
