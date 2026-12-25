interface ShipPaint {
  color: string;
  alpha: number;
}

const sprite = [
  '     s                                        ',
  '   sssss              vvvvv                   ',
  '  sssssss             vvvvv                   ',
  '  shshshs       vvvvv fffff ggggg             ',
  '  sssssss       vvvvv fffff ggggg             ',
  '  shshshs ggggg fffff vvvvv fffff vvvvv       ',
  '  sssssss ggggg fffff vvvvv fffff vvvvv       ',
  'hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh',
  'hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh ',
  ' hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh  ',
  '  hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh   ',
];

const paints: Partial<Record<string, ShipPaint>> = {
  s: { color: '#f7f8f8', alpha: 0.95 },
  f: { color: '#8a8f98', alpha: 0.9 },
  v: { color: '#8b7cf6', alpha: 1 },
  g: { color: '#4ade80', alpha: 0.9 },
  h: { color: '#8a8f98', alpha: 0.55 },
};

export const shipWidth = sprite[0].length;
export const shipHeight = sprite.length;

export function shipPaint(column: number, rowsAboveKeel: number) {
  const row = sprite.length - 1 - rowsAboveKeel;
  return paints[sprite[row]?.[column] ?? ''];
}

const margin = 2;

export function drawShip(cell: number, dot: number, density: number) {
  const width = (shipWidth + margin * 2) * cell;
  const height = (shipHeight + margin) * cell;
  const createLayer = (paint: (context: CanvasRenderingContext2D) => void) => {
    const layer = document.createElement('canvas');
    layer.width = width * density;
    layer.height = height * density;
    const context = layer.getContext('2d');
    if (context) {
      context.scale(density, density);
      paint(context);
    }
    return layer;
  };
  const visitShip = (visit: (x: number, y: number, paint: ShipPaint) => void) => {
    for (let row = 0; row < shipHeight; row++) {
      for (let column = 0; column < shipWidth; column++) {
        const paint = shipPaint(column, shipHeight - 1 - row);
        if (paint) visit((column + margin) * cell, (row + margin) * cell, paint);
      }
    }
  };

  const outline = createLayer((context) => {
    visitShip((x, y) => context.fillRect(x - margin * cell, y - margin * cell, cell * 5, cell * 3));
  });
  const body = createLayer((context) => {
    visitShip((x, y, { color, alpha }) => {
      context.globalAlpha = alpha;
      context.fillStyle = color;
      context.fillRect(x, y, dot, dot);
    });
  });
  return { outline, body, width, height, margin };
}
