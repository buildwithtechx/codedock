export interface TerminalLine {
  text: string;
  command?: boolean;
  live?: boolean;
}

const lines: TerminalLine[] = [
  { text: 'codedock login', command: true },
  { text: 'Signed in to Acme' },
  { text: 'codedock deploy srv_8f3a21', command: true },
  { text: 'Building image' },
  { text: 'Starting container' },
  { text: 'Health checks passed' },
  { text: 'at shop.example.com', live: true },
];

const responseTicks = 14;
const promptTicks = 10;
const restingTicks = 90;
const fadingTicks = 12;

const schedule = lines.reduce<{ line: TerminalLine; start: number; end: number }[]>(
  (entries, line) => {
    const start = entries.at(-1)?.end ?? 0;
    const ticks = line.command ? promptTicks + line.text.length + 6 : responseTicks;
    entries.push({ line, start, end: start + ticks });
    return entries;
  },
  []
);

const scriptEnd = schedule[schedule.length - 1].end;

export const totalTicks = scriptEnd + restingTicks + fadingTicks;

export function terminalFrame(tick: number) {
  const visible = schedule
    .filter(({ start }) => tick >= start)
    .map(({ line, start }) => ({
      ...line,
      typed: line.command ? line.text.slice(0, Math.max(0, tick - start - promptTicks)) : line.text,
    }));
  return { visible, fading: tick >= scriptEnd + restingTicks && tick < totalTicks - 1 };
}
