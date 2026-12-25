export const chartWidth = 560;
export const chartHeight = 210;

export function linePath(points: number[]) {
  const gap = chartWidth / (points.length - 1);
  return points.reduce((path, y, index) => {
    if (index === 0) return `M0 ${y}`;
    const x = index * gap;
    const middle = x - gap / 2;
    return `${path}C${middle} ${points[index - 1]} ${middle} ${y} ${x} ${y}`;
  }, '');
}
