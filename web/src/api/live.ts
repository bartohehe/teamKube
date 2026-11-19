import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { checkSession, reportUnauthorized } from './session';
import type { Snapshot } from './types';

export const snapshotKey = ['snapshot'] as const;

/** connecting: no data yet; live: stream open; offline: showing old data. */
export type LiveStatus = 'connecting' | 'live' | 'offline';

/** Thrown while the backend is still syncing its informer caches (503). */
class NotReadyError extends Error {}

async function fetchSnapshot(): Promise<Snapshot> {
  const res = await fetch('/api/snapshot', { headers: { Accept: 'application/json' } });
  if (res.status === 401) {
    reportUnauthorized();
    throw new Error('unauthorized');
  }
  if (res.status === 503) throw new NotReadyError('syncing');
  if (!res.ok) throw new Error(`snapshot: HTTP ${res.status}`);
  return (await res.json()) as Snapshot;
}

/** Delay before re-creating an EventSource that the browser gave up on. */
const RECONNECT_MS = 3000;

/**
 * The party state, kept live.
 *
 * TanStack Query owns the data: the first load is a normal fetch, and every
 * Server-Sent Event replaces the cached snapshot with setQueryData. Mount
 * this hook once (in App), so there is a single stream per tab.
 */
export function useLiveSnapshot(onSnapshot?: (s: Snapshot) => void): { snapshot: Snapshot | undefined; status: LiveStatus } {
  const queryClient = useQueryClient();
  const [streamDown, setStreamDown] = useState(false);

  const { data } = useQuery({
    queryKey: snapshotKey,
    queryFn: fetchSnapshot,
    // The stream keeps the data fresh; never refetch on focus or timers.
    staleTime: Infinity,
    retry: true,
    retryDelay: (attempt) => Math.min(1000 * 2 ** attempt, 10_000),
  });

  useEffect(() => {
    let source: EventSource | null = null;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let closed = false;

    const connect = () => {
      source = new EventSource('/api/stream');
      source.addEventListener('snapshot', (e) => {
        const snapshot = JSON.parse((e as MessageEvent<string>).data) as Snapshot;
        queryClient.setQueryData(snapshotKey, snapshot);
        onSnapshot?.(snapshot);
        setStreamDown(false);
      });
      source.onopen = () => setStreamDown(false);
      source.onerror = () => {
        setStreamDown(true);
        // EventSource retries by itself after a dropped connection, but
        // gives up for good on an HTTP error; then we start a new one.
        if (source?.readyState === EventSource.CLOSED && !closed) {
          // A 401 also closes the stream for good; find out if that was it.
          void checkSession();
          source.close();
          timer = setTimeout(connect, RECONNECT_MS);
        }
      };
    };

    connect();
    return () => {
      closed = true;
      clearTimeout(timer);
      source?.close();
    };
    // onSnapshot must be stable (useCallback), or the stream reconnects.
  }, [queryClient, onSnapshot]);

  const status: LiveStatus = data === undefined ? 'connecting' : streamDown ? 'offline' : 'live';
  return { snapshot: data, status };
}
