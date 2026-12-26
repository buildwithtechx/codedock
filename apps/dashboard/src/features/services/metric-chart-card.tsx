import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@codedock/ui/card';
import { Skeleton } from '@codedock/ui/skeleton';
import { formatTimestamp } from './metrics-utils';

interface MetricChartCardProps {
  title: string;
  icon: React.ReactNode;
  badge: string;
  data: { time: number; value: number }[];
  isLoading: boolean;
  color: string;
  formatY: (v: number) => string;
  formatTooltip: (v: number) => string;
}

export function MetricChartCard({
  title,
  icon,
  badge,
  data,
  isLoading,
  color,
  formatY,
  formatTooltip,
}: MetricChartCardProps) {
  const gradId = `grad-${title.toLowerCase().replace(/[^a-z0-9]/g, '-')}`;
  const isShortRange =
    data.length >= 2 && data[data.length - 1].time - data[0].time < 2 * 60 * 1000;
  const formatTick = (ms: number) =>
    isShortRange
      ? new Date(ms).toLocaleTimeString([], {
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit',
        })
      : formatTimestamp(ms);

  return (
    <Card className="overflow-hidden">
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
        <div className="flex items-center gap-2">
          <div className="text-muted-foreground">{icon}</div>
          <CardTitle className="font-medium text-sm">{title}</CardTitle>
        </div>
        <span className="rounded-full bg-primary/10 px-2 py-0.5 font-mono text-primary text-xs">
          {badge}
        </span>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="space-y-2">
            <Skeleton className="h-40 w-full rounded-lg" />
          </div>
        ) : data.length === 0 ? (
          <div className="flex h-40 items-center justify-center text-muted-foreground text-sm">
            No data available
          </div>
        ) : (
          <ResponsiveContainer width="100%" height={160}>
            <AreaChart data={data} margin={{ top: 4, right: 4, left: 0, bottom: 0 }}>
              <defs>
                <linearGradient id={gradId} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor={color} stopOpacity={0.25} />
                  <stop offset="95%" stopColor={color} stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid
                strokeDasharray="3 3"
                stroke="var(--border)"
                strokeOpacity={0.5}
                vertical={false}
              />
              <XAxis
                dataKey="time"
                tickFormatter={formatTick}
                tick={{ fontSize: 10, fill: 'var(--muted-foreground)' }}
                tickLine={false}
                axisLine={false}
                minTickGap={48}
              />
              <YAxis
                tickFormatter={formatY}
                tick={{ fontSize: 10, fill: 'var(--muted-foreground)' }}
                tickLine={false}
                axisLine={false}
                width={48}
              />
              <Tooltip
                contentStyle={{
                  background: 'var(--card)',
                  border: '1px solid var(--border)',
                  borderRadius: '8px',
                  color: 'var(--foreground)',
                  fontSize: '12px',
                }}
                labelFormatter={(v) => formatTick(v as number)}
                formatter={(v) => [formatTooltip(v as number), title]}
              />
              <Area
                type="monotone"
                dataKey="value"
                stroke={color}
                strokeWidth={2}
                fill={`url(#${gradId})`}
                dot={false}
                activeDot={{ r: 4, strokeWidth: 0 }}
                isAnimationActive={false}
              />
            </AreaChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  );
}
