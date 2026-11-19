import { useEffect, useState } from 'react';
import { checkSession } from './session';

export interface LogEntry {
  /** RFC 3339 time from the kubelet, or "" when the line had none. */
  time: string;
  text: string;
}

export type LogStatus = 'loading' | 'live' | 'ended' | 'failed';

export interface PodLog {
  lines: LogEntry[];
  status: LogStatus;
  /** Error code from the server (see internal/server/logs.go). */
  error: string | null;
}

/** The view keeps at most this many lines. */
const MAX_LINES = 1000;

/** How long new lines are collected before they are rendered. */
const FLUSH_MS = 50;

export function podLogURL(namespace: string, pod: string, container: string, previous: boolean): string {
  const params = new URLSearchParams({ container });
  if (previous) params.set('previous', 'true');
  return `/api/pods/${encodeURIComponent(namespace)}/${encodeURIComponent(pod)}/logs?${params}`;
}

/**
 * Streams one container log over Server-Sent Events.
 *
 * Mount it with a React key per (pod, container, previous): a new key gives
 * a fresh component and so a fresh state, without resetting state inside an
 * effect. Lines arrive in bursts (the 500-line tail); they are collected
 * and rendered every 50 ms instead of once per line. (setTimeout, not
 * requestAnimationFrame: animation frames stop in a background tab.)
 */
export function usePodLog(url: string): PodLog {
  const [log, setLog] = useState<PodLog>({ lines: [], status: 'loading', error: null });

  useEffect(() => {
    const source = new EventSource(url);
    let pending: LogEntry[] = [];
    let timer: ReturnType<typeof setTimeout> | undefined;

    const flush = () => {
      timer = undefined;
      const batch = pending;
      pending = [];
      setLog((prev) => ({ ...prev, status: 'live', lines: [...prev.lines, ...batch].slice(-MAX_LINES) }));
    };

    // "start" comes first on every (re)connection: begin from scratch, so
    // an automatic reconnect does not repeat the tail.
    source.addEventListener('start', () => {
      pending = [];
      setLog({ lines: [], status: 'live', error: null });
    });
    source.addEventListener('line', (e) => {
      pending.push(JSON.parse((e as MessageEvent<string>).data) as LogEntry);
      timer ??= setTimeout(flush, FLUSH_MS);
    });
    source.addEventListener('end', () => {
      source.close();
      clearTimeout(timer);
      flush();
      setLog((prev) => ({ ...prev, status: 'ended' }));
    });
    source.addEventListener('failure', (e) => {
      source.close();
      const { error } = JSON.parse((e as MessageEvent<string>).data) as { error: string };
      setLog((prev) => ({ ...prev, status: 'failed', error }));
    });
    source.onerror = () => {
      // A dropped connection is retried by EventSource itself. An HTTP
      // error closes it for good.
      if (source.readyState === EventSource.CLOSED) {
        void checkSession();
        setLog((prev) => (prev.status === 'ended' ? prev : { ...prev, status: 'failed', error: 'unavailable' }));
      }
    };

    return () => {
      clearTimeout(timer);
      source.close();
    };
  }, [url]);

  return log;
}
