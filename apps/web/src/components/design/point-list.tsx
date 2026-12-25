export function PointList({ points }: { points: string[] }) {
  return (
    <ul className="text-mist mt-6 text-[15px] leading-6">
      {points.map((point) => (
        <li key={point} className="border-t border-white/8 py-3">
          {point}
        </li>
      ))}
    </ul>
  );
}
