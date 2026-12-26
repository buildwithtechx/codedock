import { useEffect, useMemo, useState } from 'react';
import type { ServerMetrics } from '#/interfaces/server';
import { websocketUrl } from '#/lib/websocket';
import { useAuthStore } from '#/stores/auth-store';

export interface LiveMetricPoint {
  time: number;
  cpu: number;
  memory: number;
  disk: number;
}

export interface LiveMetricsSnapshot {
  cpu: number;
  memory: number;
  disk: number;
  memoryUsedBytes: number;
  memoryLimitBytes: number;
  diskUsedBytes: number;
  diskTotalBytes: number;
}

function toFiniteNumber(value: unknown): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : 0;
}

function snapshotOf(payload: Partial<ServerMetrics>): LiveMetricsSnapshot {
  const memoryLimit = toFiniteNumber(payload.memory_limit_bytes);
  const memoryUsed = toFiniteNumber(payload.memory_usage_bytes);
  const diskTotal = toFiniteNumber(payload.disk_total_bytes);
  const diskUsed = toFiniteNumber(payload.disk_usage_bytes);
  return {
    cpu: toFiniteNumber(payload.cpu_usage_percentage),
    memory: memoryLimit > 0 ? (memoryUsed / memoryLimit) * 100 : 0,
    disk: diskTotal > 0 ? (diskUsed / diskTotal) * 100 : 0,
    memoryUsedBytes: memoryUsed,
    memoryLimitBytes: memoryLimit,
    diskUsedBytes: diskUsed,
    diskTotalBytes: diskTotal,
  };
}

export function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(1024));
  const value = bytes / 1024 ** i;
  return `${value.toFixed(i > 1 ? 1 : 0)} ${units[i]}`;
}

export function useServerLiveMetrics(
  serverId: string | undefined,
  initialSnapshot?: LiveMetricsSnapshot | null
) {
  const [points, setPoints] = useState<LiveMetricPoint[]>(() => {
    if (!initialSnapshot) return [];
    const now = Date.now();
    return [
      {
        time: now - 10000,
        cpu: initialSnapshot.cpu,
        memory: initialSnapshot.memory,
        disk: initialSnapshot.disk,
      },
      {
        time: now,
        cpu: initialSnapshot.cpu,
        memory: initialSnapshot.memory,
        disk: initialSnapshot.disk,
      },
    ];
  });
  const [latest, setLatest] = useState<LiveMetricsSnapshot | null>(initialSnapshot ?? null);
  const [connected, setConnected] = useState(false);
  const [generation, setGeneration] = useState(0);

  useEffect(() => {
    if (initialSnapshot && points.length === 0) {
      const now = Date.now();
      setPoints([
        {
          time: now - 10000,
          cpu: initialSnapshot.cpu,
          memory: initialSnapshot.memory,
          disk: initialSnapshot.disk,
        },
        {
          time: now,
          cpu: initialSnapshot.cpu,
          memory: initialSnapshot.memory,
          disk: initialSnapshot.disk,
        },
      ]);
      setLatest((prev) => prev ?? initialSnapshot);
    }
  }, [initialSnapshot, points.length]);

  useEffect(() => {
    if (!serverId) return;
    let cancelled = false;
    setConnected(false);
    const token = useAuthStore.getState().token;
    const protocols = token ? ['auth', token] : undefined;
    const socket = new WebSocket(websocketUrl(`/ws/servers/${serverId}/metrics`), protocols);

    socket.onopen = () => {
      if (cancelled) {
        socket.close();
        return;
      }
      setConnected(true);
    };
    socket.onclose = () => {
      if (!cancelled) setConnected(false);
    };
    socket.onerror = () => {
      if (!cancelled) setConnected(false);
    };
    socket.onmessage = (event) => {
      if (cancelled) return;
      try {
        const data = JSON.parse(event.data) as Partial<ServerMetrics>;
        const snapshot = snapshotOf(data);
        setLatest(snapshot);
        setPoints((prev) => {
          const next = [
            ...prev,
            { time: Date.now(), cpu: snapshot.cpu, memory: snapshot.memory, disk: snapshot.disk },
          ];
          if (next.length > 30) next.shift();
          return next;
        });
      } catch {
        setConnected(false);
      }
    };

    return () => {
      cancelled = true;
      setConnected(false);
      if (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING) {
        socket.close();
      }
    };
  }, [serverId, generation]);

  const cpuSeries = useMemo(
    () => points.map((point) => ({ time: point.time, value: point.cpu })),
    [points]
  );
  const memorySeries = useMemo(
    () => points.map((point) => ({ time: point.time, value: point.memory })),
    [points]
  );
  const diskSeries = useMemo(
    () => points.map((point) => ({ time: point.time, value: point.disk })),
    [points]
  );

  return {
    points,
    snapshot: latest,
    cpuSeries,
    memorySeries,
    diskSeries,
    connected,
    reconnect: () => setGeneration((value) => value + 1),
  };
}

export function snapshotFromStored(metrics: ServerMetrics | null): LiveMetricsSnapshot | null {
  if (!metrics) return null;
  return snapshotOf(metrics);
}
