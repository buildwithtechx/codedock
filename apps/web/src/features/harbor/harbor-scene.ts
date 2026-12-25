import { drawShip, shipHeight, shipPaint, shipWidth } from './ship';
import { createWordMask } from './word-mask';

interface Pointer {
  x: number;
  y: number;
  strength: number;
}

interface Dot {
  column: number;
  row: number;
  ink: number;
  grain: number;
  arrival: number;
}

const snow = '#f7f8f8';
const iris = '#8b7cf6';
const waterlineRatio = 0.64;
const reflectionStretch = 1.7;
const shipSpeed = 5;
const riseDuration = 1.8;
const settledTime = riseDuration + 0.4;
const pointerRadius = 16;
const beamWidth = 16;
const beamReach = beamWidth * 2.6;

function noise(column: number, row: number) {
  const value = Math.sin(column * 127.1 + row * 311.7) * 43758.5453;
  return value - Math.floor(value);
}

export function createHarborScene(canvas: HTMLCanvasElement, context: CanvasRenderingContext2D) {
  const { width, height } = canvas.getBoundingClientRect();
  const density = Math.min(window.devicePixelRatio, 2);
  const createLayer = (layer: HTMLCanvasElement) => {
    layer.width = Math.round(width * density);
    layer.height = Math.round(height * density);
    return layer;
  };
  createLayer(canvas);
  context.setTransform(density, 0, 0, density, 0, 0);

  const cell = width < 640 ? 3 : 6;
  const dot = cell * 0.5;
  const columns = Math.floor(width / cell);
  const rows = Math.floor(height / cell);
  const waterline = Math.floor(rows * waterlineRatio);
  const mask = createWordMask(columns, rows, waterline);

  const dots: Dot[] = [];
  for (let column = 0; column < columns; column++) {
    for (let row = 0; row < waterline; row++) {
      const ink = mask(column, row);
      if (ink < 0.35) continue;
      const heightAboveWater = (waterline - row) / waterline;
      const arrival = heightAboveWater + noise(column, row) * 0.4;
      dots.push({ column, row, ink, grain: noise(row, column), arrival });
    }
  }

  const waterDots = Array.from({ length: rows }, (_, row) =>
    Float32Array.from({ length: columns }, (_, column) => (noise(column, row) > 0.86 ? 0.13 : 0))
  );

  const paint = (
    target: CanvasRenderingContext2D,
    x: number,
    y: number,
    color: string,
    alpha: number
  ) => {
    if (alpha < 0.03) return;
    target.globalAlpha = Math.min(alpha, 1);
    target.fillStyle = color;
    target.fillRect(x * cell, y * cell, dot, dot);
  };

  const restingAlpha = ({ grain, ink }: Dot) => (0.26 + grain * 0.14) * ink;

  const restingWord = createLayer(document.createElement('canvas'));
  const restingContext = restingWord.getContext('2d');
  restingContext?.setTransform(density, 0, 0, density, 0, 0);
  for (const item of restingContext ? dots : []) {
    if (restingContext) paint(restingContext, item.column, item.row, snow, restingAlpha(item));
  }

  const drawRisingWord = (time: number) => {
    const risen = Math.min(time / riseDuration, 1) * 1.5;
    for (const item of dots) {
      const progress = Math.min((risen - item.arrival) * 4, 1);
      if (progress > 0) {
        paint(context, item.column, item.row, snow, restingAlpha(item) * progress);
      }
    }
  };

  const drawWord = (time: number, pointer: Pointer) => {
    const touched = pointer.strength > 0.01;
    context.globalAlpha = 1;
    context.drawImage(restingWord, 0, 0, width, height);
    if (touched) {
      const size = pointerRadius * 2 + 1;
      context.clearRect(
        Math.floor(pointer.x - pointerRadius) * cell,
        Math.floor(pointer.y - pointerRadius) * cell,
        size * cell,
        Math.min(size, waterline - Math.floor(pointer.y - pointerRadius)) * cell
      );
    }

    const left = Math.floor(pointer.x - pointerRadius);
    const top = Math.floor(pointer.y - pointerRadius);
    const beam = ((time * 0.11) % 1.6) * columns - columns * 0.3;
    for (const item of dots) {
      const { column, row, ink } = item;
      const near =
        touched &&
        column >= left &&
        column <= left + pointerRadius * 2 &&
        row >= top &&
        row <= top + pointerRadius * 2;
      const beamOffset = column + row * 0.5 - beam;
      const lit = Math.abs(beamOffset) < beamReach;
      if (!near && !lit) continue;

      const light = lit ? Math.exp(-((beamOffset / beamWidth) ** 2)) * 0.65 * ink : 0;
      if (!near) {
        paint(context, column, row, snow, light);
        continue;
      }
      const deltaX = column - pointer.x;
      const deltaY = row - pointer.y;
      const distance = Math.hypot(deltaX, deltaY);
      const pull = Math.max(1 - distance / pointerRadius, 0) * pointer.strength;
      const push = (pull * pull * 5) / Math.max(distance, 1);
      paint(
        context,
        column + deltaX * push,
        row + deltaY * push,
        pull > 0.12 ? iris : snow,
        restingAlpha(item) + light + pull * ink
      );
    }
  };

  const drawWater = (time: number, pointer: Pointer, shipLeft: number) => {
    const risen = Math.min(time / riseDuration, 1);
    const touched = pointer.strength > 0.01;
    for (let row = waterline + 1; row < rows; row++) {
      const depth = row - waterline;
      const fade = 1 - depth / (rows - waterline);
      const sway = Math.sin(depth * 0.55 - time * 1.4) * (0.6 + depth * 0.09);
      const height = Math.round(depth * reflectionStretch);
      const mirrorsShip = height <= shipHeight;
      for (let column = 0; column < columns; column++) {
        let ripple = 0;
        if (touched) {
          const distance = Math.hypot(column - pointer.x, (row - pointer.y) * 2);
          ripple =
            Math.sin(distance * 0.55 - time * 7) * Math.exp(-distance / 14) * pointer.strength;
        }
        const sampledColumn = Math.round(column + sway + ripple * 4);
        const ship = mirrorsShip && shipPaint(Math.round(sampledColumn - shipLeft), height - 1);
        const reflected = mask(sampledColumn, waterline - height) * 0.3 * risen;
        const crest = Math.max(ripple, 0) * 0.7;
        const strength = ship ? ship.alpha * 0.5 : reflected + waterDots[row][column] + crest;
        if (strength * fade < 0.03) continue;
        const shimmer = 0.6 + 0.4 * Math.sin(column * 0.35 + depth * 1.3 + time * 1.1);
        const color = ship ? ship.color : crest > 0.12 ? iris : snow;
        paint(context, column, row, color, strength * fade * shimmer);
      }
    }
  };

  const ship = drawShip(cell, dot, density);
  const route = columns + shipWidth;

  return {
    render(time: number, pointer: Pointer) {
      const gridPointer = { ...pointer, x: pointer.x / cell, y: pointer.y / cell };
      const shipLeft = ((shipWidth * 1.3 + time * shipSpeed) % route) - shipWidth;
      const lift = 0.5 + Math.sin(time * 1.3) * 0.5;
      const shipX = (shipLeft - ship.margin) * cell;
      const shipY = (waterline - shipHeight + 1 - ship.margin - lift) * cell;

      context.clearRect(0, 0, width, height);
      if (time < settledTime) drawRisingWord(time);
      else drawWord(time, gridPointer);
      drawWater(time, gridPointer, shipLeft);
      context.globalAlpha = 1;
      context.globalCompositeOperation = 'destination-out';
      context.drawImage(ship.outline, shipX, shipY, ship.width, ship.height);
      context.globalCompositeOperation = 'source-over';
      context.drawImage(ship.body, shipX, shipY, ship.width, ship.height);
    },
  };
}
