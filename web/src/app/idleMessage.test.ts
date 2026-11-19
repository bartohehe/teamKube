import { describe, expect, it } from 'vitest';
import type { App, Effect, Pod, Snapshot } from '../api/types';
import { idleMessage } from './idleMessage';

const pod = (name: string, effect: Effect | null = null, trouble = false): Pod => ({
  name,
  namespace: 'ns',
  node: 'm920q',
  ready: effect === null,
  restarts: 0,
  createdAt: '2026-11-17T10:00:00Z',
  effect,
  since: '2026-11-17T10:00:00Z',
  trouble,
  containers: [{ name: 'app', crashed: false }],
  owned: true,
});

const app = (name: string, pods: Pod[]): App => ({
  id: `ns/${name}`,
  namespace: 'ns',
  key: name,
  name,
  initials: 'XX',
  colorIndex: null,
  level: '1.0.0',
  promotedAt: null,
  hp: { ready: pods.filter((p) => p.ready).length, total: pods.length },
  effects: pods.flatMap((p) => (p.effect ? [p.effect] : [])),
  trouble: pods.filter((p) => p.trouble).length,
  addresses: [],
  pods,
  cpu: null,
  memory: null,
  images: [],
  volumes: [],
  secrets: 0,
  workloads: [],
});

const snapshot = (apps: App[], system: Pod[] = []): Snapshot => ({
  journey: { since: null, nodes: 1, apps: apps.length, pods: 0, trouble: 0 },
  apps,
  system,
  capabilities: { metrics: false, gatewayApi: false, certManager: false },
  nodes: [],
  places: [],
  log: [],
});

const crash: Effect = { kind: 'unconscious', severity: 'failed', reason: 'CrashLoopBackOff' };
const evicted: Effect = { kind: 'unconscious', severity: 'failed', reason: 'Evicted' };
const rising: Effect = { kind: 'rising', severity: 'pending', reason: 'ContainerCreating' };
const noRoom: Effect = { kind: 'noRoom', severity: 'pending', reason: 'Unschedulable' };

const party = { screen: 'party' } as const;

describe('idleMessage on the party screen', () => {
  it.each([
    ['no data yet', undefined, 'Łączę się z klastrem.'],
    ['empty party', snapshot([]), 'W drużynie nikogo jeszcze nie ma.'],
    ['all healthy', snapshot([app('MyMind', [pod('mm-0')])]), 'Cała drużyna w pełni sił. Nic nie wymaga uwagi.'],
    [
      'crash loop beats an earlier pending pod',
      snapshot([app('AdGuard', [pod('ag-0', rising, true)]), app('LogiQ', [pod('lq-api', crash, true)])]),
      'lq-api w LogiQ padł i wstaje coraz wolniej (CrashLoopBackOff).',
    ],
    ['other failure', snapshot([app('LogiQ', [pod('lq-api', evicted, true)])]), 'lq-api w LogiQ padł (Evicted).'],
    ['rising too long', snapshot([app('LogiQ', [pod('lq-api', rising, true)])]), 'lq-api w LogiQ wciąż wstaje.'],
    ['rising but not yet trouble', snapshot([app('LogiQ', [pod('lq-api', rising, false)])]), 'Cała drużyna w pełni sił.'],
    ['unschedulable', snapshot([app('LogiQ', [pod('lq-api', noRoom, true)])]), 'czeka na miejsce w obozie'],
    ['system trouble', snapshot([app('MyMind', [pod('mm-0')])], [pod('coredns-1', crash, true)]), 'Kłopot na Zapleczu: coredns-1'],
  ])('%s', (_, snap, want) => {
    expect(idleMessage(party, snap, 'live')).toContain(want);
  });

  it('warns when the stream is down', () => {
    expect(idleMessage(party, snapshot([]), 'offline')).toContain('Straciłem połączenie');
  });
});

describe('idleMessage on a card', () => {
  const snap = snapshot([app('LogiQ', [pod('lq-api', crash, true)]), app('MyMind', [pod('mm-0')])]);

  it.each([
    ['ns/LogiQ', 'LogiQ ma kłopot: Nieprzytomny: CrashLoopBackOff.'],
    ['ns/MyMind', 'MyMind jest w pełni sił.'],
    ['ns/gone', 'Nie ma takiej postaci w drużynie.'],
  ])('%s', (appId, want) => {
    expect(idleMessage({ screen: 'hero', appId }, snap, 'live')).toContain(want);
  });
});
