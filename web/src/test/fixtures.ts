/** Builders for snapshot objects in tests. */
import type { App, Effect, Pod, Snapshot } from '../api/types';

export function makePod(name: string, over: Partial<Pod> = {}): Pod {
  return {
    name,
    namespace: 'ns',
    node: 'm920q',
    ready: true,
    restarts: 0,
    createdAt: '2026-11-17T10:00:00Z',
    effect: null,
    since: '2026-11-17T10:00:00Z',
    trouble: false,
    containers: [{ name: 'app', crashed: false }],
    owned: true,
    ...over,
  };
}

export function makeApp(name: string, pods: Pod[], over: Partial<App> = {}): App {
  const active = pods.filter((p) => p.effect?.kind !== 'resting');
  return {
    id: `ns/${name}`,
    namespace: 'ns',
    key: name,
    name,
    initials: 'XX',
    colorIndex: null,
    level: '1.0.0',
    promotedAt: null,
    hp: { ready: active.filter((p) => p.ready).length, total: active.length },
    effects: pods.flatMap((p) => (p.effect ? [p.effect] : [])),
    trouble: pods.filter((p) => p.trouble).length,
    addresses: [],
    pods,
    cpu: null,
    memory: null,
    images: [],
    volumes: [],
    secrets: 0,
    workloads: [{ kind: 'Deployment', name }],
    ...over,
  };
}

export function makeSnapshot(apps: App[], system: Pod[] = [], over: Partial<Snapshot> = {}): Snapshot {
  return {
    journey: { since: null, nodes: 1, apps: apps.length, pods: 0, trouble: 0 },
    apps,
    system,
    capabilities: { metrics: false, gatewayApi: false, certManager: false },
    nodes: [],
    places: [],
    log: [],
    ...over,
  };
}

export const crash: Effect = { kind: 'unconscious', severity: 'failed', reason: 'CrashLoopBackOff' };
export const creating: Effect = { kind: 'rising', severity: 'pending', reason: 'ContainerCreating' };
