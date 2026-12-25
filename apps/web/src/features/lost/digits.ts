const digits = ['4', '0', '4'];
const tilts = [-0.06, 0.03, 0.13];
const sunk = [0.1, 0.16, 0.22];
const font = (size: number) => `600 ${size}px Inter, sans-serif`;
const capHeight = 0.73;
const advance = 0.68;

export interface DigitDot {
  digit: number;
  column: number;
  row: number;
  ink: number;
}

export function createDigitDots(center: number, waterline: number, height: number): DigitDot[] {
  const size = height / capHeight;
  const reach = Math.ceil(size);
  const canvas = document.createElement('canvas');
  canvas.width = reach * 2;
  canvas.height = reach * 2;
  const context = canvas.getContext('2d', { willReadFrequently: true });
  if (!context || reach < 1) return [];

  return digits.flatMap((character, digit) => {
    context.resetTransform();
    context.clearRect(0, 0, canvas.width, canvas.height);
    context.translate(reach, reach);
    context.rotate(tilts[digit]);
    context.font = font(size);
    context.textAlign = 'center';
    context.fillStyle = '#fff';
    context.fillText(character, 0, height / 2);

    const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
    const left = Math.round(center + (digit - 1) * size * advance) - reach;
    const top = Math.round(waterline - height * (0.5 - sunk[digit])) - reach;
    const dots: DigitDot[] = [];
    for (let row = 0; row < canvas.height; row++) {
      for (let column = 0; column < canvas.width; column++) {
        const ink = data[(row * canvas.width + column) * 4 + 3] / 255;
        if (ink >= 0.35) dots.push({ digit, column: left + column, row: top + row, ink });
      }
    }
    return dots;
  });
}
