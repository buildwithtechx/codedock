import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, expect, it } from 'vitest';
import { CapabilityTabs } from '#/features/fleet/capability-tabs';

afterEach(cleanup);

const sections = ['Servers', 'Access', 'Backups'].map((title) => ({
  title,
  body: `${title} body`,
  points: [`${title} point`],
}));

it('moves between capabilities with the keyboard', () => {
  render(<CapabilityTabs sections={sections} />);
  const [first, second, last] = screen.getAllByRole('tab');
  const steps: [string, HTMLElement][] = [
    ['ArrowDown', second],
    ['ArrowUp', first],
    ['ArrowUp', last],
    ['ArrowDown', first],
    ['End', last],
    ['Home', first],
  ];
  for (const [key, expected] of steps) {
    fireEvent.keyDown(screen.getByRole('tab', { selected: true }), { key });
    expect(document.activeElement).toBe(expected);
    expect(expected.getAttribute('aria-selected')).toBe('true');
    expect(screen.getAllByRole('tab').filter((tab) => tab.tabIndex === 0)).toEqual([expected]);
  }
});
