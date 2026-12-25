const word = 'Codedock';
const fontWeight = 600;

export type WordMask = (column: number, row: number) => number;

export function createWordMask(columns: number, rows: number, baseline: number): WordMask {
  if (columns < 1 || rows < 1) return () => 0;
  const canvas = document.createElement('canvas');
  canvas.width = columns;
  canvas.height = rows;
  const context = canvas.getContext('2d', { willReadFrequently: true });
  if (!context) return () => 0;

  const font = (size: number) => `${fontWeight} ${size}px Inter, sans-serif`;
  context.font = font(100);
  const size = ((columns * 0.94) / context.measureText(word).width) * 100;
  context.font = font(size);
  context.textAlign = 'center';
  context.fillStyle = '#fff';
  context.fillText(word, columns / 2, baseline);

  const { data } = context.getImageData(0, 0, columns, rows);
  return (column, row) => {
    if (column < 0 || column >= columns || row < 0 || row >= rows) return 0;
    return data[(row * columns + column) * 4 + 3] / 255;
  };
}

export function loadWordFont() {
  return document.fonts.load(`${fontWeight} 100px Inter`, word);
}
