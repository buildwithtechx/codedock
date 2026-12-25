import type { ScenePointer } from '#/lib/run-scene';
import { drawCrate } from './crate';
import { createDigitDots } from './digits';
import { createDotPanel, live, noise, snow } from './dot-panel';
import { createLighthouse, lampRow } from './lighthouse';

const waterlineRatio = 0.8;
const riseDuration = 2.2;
const beamSpread = 0.13;
const glowRadius = 7;
const textReach = 320;

export function createLostScene(canvas: HTMLCanvasElement, context: CanvasRenderingContext2D) {
  const panel = createDotPanel(canvas, context);
  const { columns, rows, cell, compact, plot } = panel;
  const waterline = Math.floor(rows * waterlineRatio);
  const waterRows = rows - waterline;
  const narrow = columns * cell < 1024;
  const digitHeight = Math.round(Math.min(columns * (narrow ? 0.25 : 0.27), rows * 0.32));
  const digitCenter = Math.round(columns * (narrow ? 0.4 : 0.47));
  const towerHeight = digitHeight + (compact ? 8 : 10);
  const lighthouse = createLighthouse(towerHeight);
  const lamp = {
    column: Math.round(columns * (compact ? 0.88 : 0.87)),
    row: waterline - towerHeight + lampRow,
  };
  const farthest = Math.hypot(columns, rows);

  const locate = (column: number, row: number) => {
    const across = lamp.column - column;
    const down = row - lamp.row;
    return { angle: Math.atan2(down, across), distance: Math.hypot(across, down) };
  };
  const placeDot = (column: number, row: number, grain: number) => ({
    column,
    row,
    grain,
    ...locate(column, row),
  });

  const digits = createDigitDots(digitCenter, waterline, digitHeight).map((item) => ({
    ...item,
    grain: noise(item.column, item.row),
  }));
  const dust: ReturnType<typeof placeDot>[] = [];
  const stars: ReturnType<typeof placeDot>[] = [];
  const water: ReturnType<typeof placeDot>[] = [];
  for (let row = 0; row < rows; row++) {
    for (let column = 0; column < columns; column++) {
      const grain = noise(column + 7, row + 3);
      if (row >= waterline) {
        if (grain > 0.62) water.push(placeDot(column, row, grain));
        continue;
      }
      if ((column + row) % 2 === 0) dust.push(placeDot(column, row, grain));
      const besideText = Math.abs(column - columns / 2) * cell > textReach;
      if (grain > 0.994 && (row > rows * 0.52 || besideText)) {
        stars.push(placeDot(column, row, noise(row, column)));
      }
    }
  }

  let beam = 0;
  let previousTime = Number.NEGATIVE_INFINITY;

  const lightAt = (angle: number, distance: number) => {
    const offset = Math.abs(angle - beam);
    if (offset > beamSpread * 2.4) return 0;
    return Math.exp(-((offset / beamSpread) ** 2)) * (1 - (distance / farthest) * 0.6);
  };

  const aimBeam = (time: number, pointer: ScenePointer) => {
    const patrol = 0.36 + Math.sin(time * 0.42 - 2.6) * 0.42;
    const { angle } = locate(pointer.x / cell, pointer.y / cell);
    const aim = Math.min(Math.max(angle, -1.3), 1.25);
    const target = patrol + (aim - patrol) * pointer.strength;
    beam += (target - beam) * Math.min((time - previousTime) * 7, 1);
    previousTime = time;
  };

  const drawSky = (time: number) => {
    for (const { column, row, grain } of stars) {
      plot(column, row, snow, 0.16 + 0.16 * Math.sin(time * (0.4 + grain) + grain * 40));
    }
    for (const { column, row, angle, distance, grain } of dust) {
      plot(column, row, snow, lightAt(angle, distance) * (0.07 + grain * 0.12));
    }
  };

  const digitDrop = (digit: number, time: number) => {
    const progress = Math.min(Math.max((time - digit * 0.18) / riseDuration, 0), 1);
    return (1 - progress) ** 3 * digitHeight * 1.1 + Math.sin(time * 0.9 + digit * 1.7) * 0.9;
  };

  const drawDigits = (time: number) => {
    const drops = [0, 1, 2].map((digit) => digitDrop(digit, time));
    for (const { digit, column, row, ink, grain } of digits) {
      const y = row + drops[digit];
      const { angle, distance } = locate(column, y);
      const light = lightAt(angle, distance);
      if (y < waterline - 1) {
        plot(column, y, snow, ink * (0.13 + grain * 0.09 + light * 0.95));
      }
      const depth = (waterline - y) * 0.62;
      if (depth <= 0 || depth >= waterRows || row % 2 !== 0) continue;
      const mirrored = waterline + Math.round(depth);
      const sway = Math.sin(mirrored * 0.7 - time * 1.5) * (0.5 + depth * 0.09);
      const fade = 1 - depth / waterRows;
      plot(column + sway, mirrored, snow, ink * fade * (0.07 + light * 0.4));
    }
  };

  const drawWater = (time: number) => {
    for (const { column, row, angle, distance, grain } of water) {
      const depth = (row - waterline) / waterRows;
      const swell = Math.max(Math.sin(column * 0.16 + row * 0.9 - time * 0.9), 0);
      const streak = Math.exp(-(((column - lamp.column) / (2 + depth * 9)) ** 2)) * 0.4;
      const sparkle = swell * (lightAt(angle, distance) * 0.7 + streak);
      plot(column, row, snow, ((grain > 0.9 ? 0.1 : 0) + sparkle) * (1 - depth * 0.75));
    }
  };

  const drawLighthouse = (time: number) => {
    for (const { column, row, color, alpha } of lighthouse) {
      plot(lamp.column + column, waterline - towerHeight + row, color, alpha);
    }
    const glow = 0.32 + 0.06 * Math.sin(time * 3);
    for (let row = -glowRadius; row <= glowRadius; row++) {
      for (let column = -glowRadius; column <= glowRadius; column++) {
        const distance = Math.hypot(column, row);
        if (distance < 3 || distance > glowRadius) continue;
        plot(lamp.column + column, lamp.row + row, snow, glow * (1 - distance / glowRadius));
      }
    }
  };

  const drawLostCrate = (time: number) => {
    const x = columns * (compact ? 0.2 : 0.16) + Math.sin(time * 0.17) * columns * 0.03;
    const y = waterline + waterRows * 0.42 + Math.sin(time * 1.1) * 0.6;
    const { angle, distance } = locate(x, y);
    const light = lightAt(angle, distance);
    drawCrate(panel, x, y, time, light);
    const spread = (time * 7) % 14;
    for (let step = 0; light > 0.2 && step < 48; step++) {
      const turn = (step / 48) * Math.PI * 2;
      const ringY = y + Math.sin(turn) * (spread + 12) * 0.4;
      if (ringY < waterline) continue;
      plot(x + Math.cos(turn) * (spread + 12), ringY, live, light * (1 - spread / 14));
    }
  };

  return {
    render(time: number, pointer: ScenePointer) {
      aimBeam(time, pointer);
      panel.clear();
      drawSky(time);
      drawWater(time);
      drawDigits(time);
      drawLighthouse(time);
      drawLostCrate(time);
      panel.show();
    },
  };
}
