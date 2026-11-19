import { describe, expect, it } from 'vitest';
import type { NodeView, Place } from '../api/types';
import { makeSnapshot } from '../test/fixtures';
import { actionMessage } from '../text/actions';
import { actionsReducer, renewBusy, type ActionRecord } from './actions';
import { idleMessage } from './idleMessage';

const now = new Date(2026, 10, 19, 22, 0);
const daysAgo = (d: number) => new Date(now.getTime() - d * 86_400_000).toISOString();
const inDays = (d: number) => new Date(now.getTime() + d * 86_400_000).toISOString();

const node = (over: Partial<NodeView> = {}): NodeView => ({
  name: 'm920q',
  ready: true,
  since: daysAgo(6),
  model: 'ThinkCentre M920q',
  cpu: { usage: 1900, of: 6000, basis: 'limit' },
  memory: { usage: 9 * 2 ** 30, of: 16 * 2 ** 30, basis: 'limit' },
  disk: null,
  pods: { used: 14, capacity: 110 },
  ...over,
});

const place = (host: string, state: 'valid' | 'expiring' | 'expired', notAfter: string): Place => ({
  host,
  url: `https://${host}`,
  secure: true,
  appId: 'courses/courses',
  appName: 'Portal kursów',
  initials: 'PK',
  colorIndex: null,
  certificate: { namespace: 'courses', name: 'kursy-tls', notAfter, state, reason: '' },
});

const camp = { screen: 'camp' } as const;
const map = { screen: 'map' } as const;

describe('idle message on the camp', () => {
  it('describes one node with load and the free slot', () => {
    expect(idleMessage(camp, makeSnapshot([], [], { nodes: [node()] }), 'live', now)).toBe(
      'm920q pracuje od 6 dni. Procesor 32%, pamięć 56%. Obok czeka miejsce na kolejny węzeł.',
    );
  });
  it('leaves out load without metrics', () => {
    expect(idleMessage(camp, makeSnapshot([], [], { nodes: [node({ cpu: null, memory: null })] }), 'live', now)).toBe(
      'm920q pracuje od 6 dni. Obok czeka miejsce na kolejny węzeł.',
    );
  });
  it('puts a node that is down first', () => {
    const down = node({ name: 'pc2', ready: false, since: new Date(now.getTime() - 5 * 60_000).toISOString() });
    expect(idleMessage(camp, makeSnapshot([], [], { nodes: [node(), down] }), 'live', now)).toContain('pc2 nie odpowiada od 5 min');
  });
  it('summarises several healthy nodes', () => {
    expect(idleMessage(camp, makeSnapshot([], [], { nodes: [node(), node({ name: 'pc2' })] }), 'live', now)).toBe('2 węzły, wszystkie gotowe.');
  });
});

describe('idle message on the map', () => {
  const certs = { capabilities: { metrics: false, gatewayApi: false, certManager: true } };
  it('warns about the worst certificate', () => {
    const snap = makeSnapshot([], [], { ...certs, places: [place('a.home.arpa', 'expiring', inDays(5.5)), place('kursy.home.arpa', 'expired', daysAgo(1))] });
    expect(idleMessage(map, snap, 'live', now)).toContain('Ochrona kursy.home.arpa wygasła');
  });
  it('counts days until expiry', () => {
    const snap = makeSnapshot([], [], { ...certs, places: [place('kursy.home.arpa', 'expiring', inDays(5.5))] });
    expect(idleMessage(map, snap, 'live', now)).toBe('Ochrona kursy.home.arpa wygasa za 6 dni. Odnów ją, zanim przeglądarka zacznie ostrzegać.');
  });
  it('is calm when all certificates are valid, and explains a missing cert-manager', () => {
    const valid = [place('a.home.arpa', 'valid', inDays(60))];
    expect(idleMessage(map, makeSnapshot([], [], { ...certs, places: valid }), 'live', now)).toBe('Wszystkie certyfikaty są ważne.');
    expect(idleMessage(map, makeSnapshot([], [], { places: valid }), 'live', now)).toContain('gdy w klastrze będzie cert-manager');
  });
});

describe('Odnów ochronę', () => {
  const before = inDays(5);
  const record: ActionRecord = {
    id: 1, kind: 'renew', appId: 'courses/courses', appName: 'Portal kursów', namespace: 'courses',
    host: 'kursy.home.arpa', certBefore: before, replaced: [], existing: [], status: 'sending', changed: [], visit: 0,
  };

  it('waits for a new valid certificate, then names its end date', () => {
    let state = actionsReducer([], { type: 'start', record });
    expect(renewBusy(state, 'kursy.home.arpa')).toBe(true);
    expect(actionMessage(state[0]!, now)).toBe('Odnawiam ochronę kursy.home.arpa. cert-manager wystawia nowy certyfikat.');

    const old = makeSnapshot([], [], { places: [place('kursy.home.arpa', 'expiring', before)] });
    state = actionsReducer(state, { type: 'accepted', id: 1, changed: ['certificate/kursy-tls'], snapshot: old });
    expect(state[0]!.status).toBe('running');

    const renewed = makeSnapshot([], [], { places: [place('kursy.home.arpa', 'valid', new Date(2027, 1, 15, 12).toISOString())] });
    state = actionsReducer(state, { type: 'snapshot', snapshot: renewed });
    expect(state[0]!.status).toBe('done');
    expect(actionMessage(state[0]!, now)).toBe('Ochrona kursy.home.arpa odnowiona do 15 lutego 2027.');
    expect(renewBusy(state, 'kursy.home.arpa')).toBe(false);
  });

  it('explains missing RBAC', () => {
    let state = actionsReducer([], { type: 'start', record });
    state = actionsReducer(state, { type: 'failed', id: 1, error: 'forbidden', changed: [] });
    expect(actionMessage(state[0]!, now)).toBe(
      'Nie udało się odnowić ochrony kursy.home.arpa: brak uprawnień do certificates/status w namespace courses. Sprawdź RBAC panelu.',
    );
  });
});
