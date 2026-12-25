type Color = readonly [number, number, number];

export const night: Color = [8, 9, 10];
export const snow: Color = [247, 248, 248];
export const fog: Color = [138, 143, 152];
export const iris: Color = [139, 124, 246];
export const live: Color = [74, 222, 128];

export type { Color };

export function noise(column: number, row: number) {
  const value = Math.sin(column * 127.1 + row * 311.7) * 43758.5453;
  return value - Math.floor(value);
}

function createGaps(context: CanvasRenderingContext2D, cell: number) {
  const tile = document.createElement('canvas');
  tile.width = cell;
  tile.height = cell;
  const tileContext = tile.getContext('2d');
  if (!tileContext) return null;
  tileContext.fillStyle = `rgb(${night.join(' ')})`;
  tileContext.fillRect(0, 0, cell, cell);
  tileContext.clearRect(0, 0, cell / 2, cell / 2);
  return context.createPattern(tile, 'repeat');
}

export function createDotPanel(canvas: HTMLCanvasElement, context: CanvasRenderingContext2D) {
  const { width, height } = canvas.getBoundingClientRect();
  const density = window.devicePixelRatio > 1 ? 2 : 1;
  const compact = width < 640;
  const cell = compact ? 3 : 6;
  const columns = Math.max(Math.ceil(width / cell), 1);
  const rows = Math.max(Math.ceil(height / cell), 1);
  canvas.width = Math.round(width * density);
  canvas.height = Math.round(height * density);

  const grid = document.createElement('canvas');
  grid.width = columns;
  grid.height = rows;
  const gridContext = grid.getContext('2d');
  const image = new ImageData(columns, rows);
  const pixels = image.data;
  const gaps = createGaps(context, cell * density);

  const blend = (column: number, row: number, color: Color, alpha: number) => {
    if (alpha < 0.004 || column < 0 || column >= columns || row < 0 || row >= rows) return;
    const index = (row * columns + column) * 4;
    const amount = Math.min(alpha, 1);
    for (let channel = 0; channel < 3; channel++) {
      pixels[index + channel] += (color[channel] - pixels[index + channel]) * amount;
    }
  };

  return {
    columns,
    rows,
    cell,
    compact,
    plot(x: number, y: number, color: Color, alpha: number) {
      const column = Math.floor(x);
      const row = Math.floor(y);
      const right = x - column;
      const below = y - row;
      blend(column, row, color, alpha * (1 - right) * (1 - below));
      if (right > 0) blend(column + 1, row, color, alpha * right * (1 - below));
      if (below > 0) blend(column, row + 1, color, alpha * (1 - right) * below);
      if (right > 0 && below > 0) blend(column + 1, row + 1, color, alpha * right * below);
    },
    clear() {
      for (let index = 0; index < pixels.length; index += 4) {
        pixels[index] = night[0];
        pixels[index + 1] = night[1];
        pixels[index + 2] = night[2];
        pixels[index + 3] = 255;
      }
    },
    show() {
      gridContext?.putImageData(image, 0, 0);
      context.imageSmoothingEnabled = false;
      context.drawImage(grid, 0, 0, columns * cell * density, rows * cell * density);
      if (!gaps) return;
      context.fillStyle = gaps;
      context.fillRect(0, 0, canvas.width, canvas.height);
    },
  };
}
