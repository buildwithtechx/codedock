import { type Color, fog, iris, snow } from './dot-panel';

interface LighthouseDot {
  column: number;
  row: number;
  color: Color;
  alpha: number;
}

const lampRows = 9;
const rockRows = 6;
const bandRows = 7;

export const lampRow = 5;

function towerPaint(row: number) {
  const banded = Math.floor(row / bandRows) % 2 === 1;
  return banded ? { color: iris, alpha: 0.85 } : { color: snow, alpha: 0.8 };
}

export function createLighthouse(height: number): LighthouseDot[] {
  const dots: LighthouseDot[] = [];
  const line = (row: number, half: number, color: Color, alpha: number) => {
    for (let column = -half; column <= half; column++) dots.push({ column, row, color, alpha });
  };

  line(0, 0, fog, 0.9);
  line(1, 1, iris, 0.9);
  line(2, 2, iris, 0.9);
  line(3, 3, iris, 0.9);
  for (const row of [4, 5, 6]) {
    for (const column of [-2, 2]) dots.push({ column, row, color: fog, alpha: 0.8 });
    line(row, 1, snow, 1);
  }
  line(7, 5, fog, 0.9);
  line(8, 4, fog, 0.6);

  const towerRows = Math.max(height - lampRows - rockRows, 1);
  for (let row = 0; row < towerRows; row++) {
    const half = Math.round(3 + (row / towerRows) * 2.4);
    const { color, alpha } = towerPaint(row);
    for (let column = -half; column <= half; column++) {
      const window = column === 0 && row % (bandRows * 2) === 3;
      if (window) continue;
      const shade = 1 - ((column + half) / (half * 2)) * 0.55;
      dots.push({ column, row: lampRows + row, color, alpha: alpha * shade });
    }
  }
  for (let row = 0; row < rockRows; row++) {
    const half = 7 + Math.round(row * 1.7);
    line(lampRows + towerRows + row, half, fog, 0.22 + (rockRows - row) * 0.03);
  }
  return dots;
}
