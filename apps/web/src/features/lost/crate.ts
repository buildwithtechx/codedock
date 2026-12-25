import { type createDotPanel, iris, live, night } from './dot-panel';

type Panel = ReturnType<typeof createDotPanel>;

const width = 17;
const height = 8;
const door = 13;

function panelAlpha(column: number, row: number) {
  const edge = row === 0 || row === height - 1 || column === 0 || column === width - 1;
  if (edge) return 0.95;
  return column === door || (column < door && column % 3 === 0) ? 0.8 : 0.3;
}

export function drawCrate(panel: Panel, x: number, y: number, time: number, light: number) {
  const lean = 0.13 + Math.sin(time * 0.8) * 0.06;
  const place = (column: number, row: number) => {
    const across = column - width / 2;
    const down = row - height / 2;
    return [x + across, y + down + across * lean] as const;
  };
  for (let column = -1; column <= width; column++) {
    for (let row = -1; row < height; row++) {
      const [left, top] = place(column, row);
      panel.plot(Math.round(left), top, night, 1);
    }
  }
  for (let column = 0; column < width; column++) {
    for (let row = 0; row < height; row++) {
      const afloat = 1 - Math.max(row - height + 3, 0) * 0.25;
      const [left, top] = place(column, row);
      panel.plot(
        Math.round(left),
        top,
        iris,
        panelAlpha(column, row) * afloat * (0.6 + light * 0.6)
      );
    }
  }
  const signal = Math.max(Math.sin(time * 4), 0);
  const [left, top] = place(door, -2);
  panel.plot(Math.round(left), Math.round(top), live, 0.3 + signal * 0.7);
}
