import { describe, expect, it } from 'vitest';
import { crash, creating, makeApp, makePod, makeSnapshot } from '../test/fixtures';
import { actionMessage } from '../text/actions';
import {
  actionsReducer,
  appBusy,
  currentRecord,
  podKey,
  replacedBy,
  restartingPods,
  withPanelRestarts,
  type ActionKind,
  type ActionRecord,
} from './actions';

const T0 = '2026-11-17T10:00:00Z';
const T1 = '2026-11-17T21:41:00Z';

const broken = makePod('api-old', { ready: false, effect: crash, trouble: true });
const web = makePod('web-1');
const logiq = makeApp('LogiQ', [broken, web]);

function record(kind: ActionKind, over: Partial<ActionRecord> = {}): ActionRecord {
  return {
    id: 1,
    kind,
    appId: logiq.id,
    appName: logiq.name,
    namespace: 'ns',
    pod: kind === 'revive' ? broken.name : undefined,
    replaced: replacedBy(kind, logiq, kind === 'revive' ? broken : undefined),
    existing: logiq.pods.map(podKey),
    status: 'sending',
    changed: [],
    visit: 0,
    ...over,
  };
}

function run(r: ActionRecord, ...snapshots: ReturnType<typeof makeSnapshot>[]): ActionRecord {
  let state = actionsReducer([], { type: 'start', record: r });
  state = actionsReducer(state, { type: 'accepted', id: r.id, changed: ['pod/x'], snapshot: undefined });
  for (const s of snapshots) state = actionsReducer(state, { type: 'snapshot', snapshot: s });
  return state[0]!;
}

describe('Wskrześ', () => {
  it('waits while the old pod is still there', () => {
    const r = run(record('revive'), makeSnapshot([logiq]));
    expect(r.status).toBe('running');
    expect(actionMessage(r)).toBe('Wskrzeszam api-old. Pod uruchamia się od nowa.');
  });

  it('waits for the replacement to become ready', () => {
    const starting = makePod('api-new', { ready: false, effect: creating, createdAt: T1 });
    expect(run(record('revive'), makeSnapshot([makeApp('LogiQ', [starting, web])])).status).toBe('running');
  });

  it('is done when a new pod is ready, and says the app is healthy again', () => {
    const fresh = makePod('api-new', { createdAt: T1 });
    const r = run(record('revive'), makeSnapshot([makeApp('LogiQ', [fresh, web])]));
    expect(r.status).toBe('done');
    expect(actionMessage(r)).toBe('api-old wskrzeszony. LogiQ znów w pełni sił.');
  });

  it('does not claim full health when another pod still fails', () => {
    const other = makePod('db-0', { ready: false, effect: crash });
    const fresh = makePod('api-new', { createdAt: T1 });
    const r = run(record('revive'), makeSnapshot([makeApp('LogiQ', [fresh, other, web])]));
    expect(actionMessage(r)).toBe('api-old wskrzeszony.');
  });

  it('treats a StatefulSet pod back under the same name as new', () => {
    const sameName = makePod('api-old', { createdAt: T1 });
    expect(run(record('revive'), makeSnapshot([makeApp('LogiQ', [sameName, web])])).status).toBe('done');
  });

  it('finishes an orphan as soon as it is gone', () => {
    const r = run(record('revive', { orphan: true }), makeSnapshot([makeApp('LogiQ', [web])]));
    expect(r.status).toBe('done');
    expect(actionMessage(r)).toContain('nie wróci');
  });

  it('stays done when the app gets worse later', () => {
    const fresh = makePod('api-new', { createdAt: T1 });
    const later = makePod('api-new', { createdAt: T1, ready: false, effect: crash });
    const r = run(record('revive'), makeSnapshot([makeApp('LogiQ', [fresh, web])]), makeSnapshot([makeApp('LogiQ', [later, web])]));
    expect(r.status).toBe('done');
  });
});

describe('Odnów siły', () => {
  it('replaces only pods with a controller', () => {
    const bare = makePod('debug', { owned: false });
    expect(replacedBy('restart', makeApp('LogiQ', [web, bare]), undefined)).toEqual([podKey(web)]);
  });

  it('is done when no old pod is left and every pod is ready', () => {
    const r1 = makePod('api-new', { createdAt: T1 });
    const r2 = makePod('web-2', { createdAt: T1 });
    const halfway = run(record('restart'), makeSnapshot([makeApp('LogiQ', [r1, web])]));
    expect(halfway.status).toBe('running');
    expect(actionMessage(halfway)).toBe('LogiQ odnawia siły. Wszystkie pody uruchamiają się od nowa, po kolei.');

    const done = run(record('restart'), makeSnapshot([makeApp('LogiQ', [r1, r2])]));
    expect(done.status).toBe('done');
    expect(actionMessage(done)).toBe('LogiQ odnowił siły. Wszystkie pody działają.');
  });
});

describe('Odpraw z drużyny', () => {
  it('is done when the server accepts it', () => {
    let state = actionsReducer([], { type: 'start', record: record('dismiss') });
    state = actionsReducer(state, {
      type: 'accepted',
      id: 1,
      changed: ['deployment/logiq-api', 'deployment/logiq-web'],
      snapshot: undefined,
    });
    expect(actionMessage(state[0]!)).toBe(
      'LogiQ opuścił drużynę. Usunięto logiq-api, logiq-web. Dane na dyskach zostały.',
    );
  });
});

describe('failures', () => {
  const fail = (kind: ActionKind, error: string, changed: string[] = []) => {
    let state = actionsReducer([], { type: 'start', record: record(kind) });
    state = actionsReducer(state, { type: 'failed', id: 1, error, changed });
    return actionMessage(state[0]!);
  };

  it.each([
    ['revive', 'forbidden', 'Nie udało się wskrzesić api-old: brak uprawnień do usuwania podów w namespace ns. Sprawdź RBAC panelu.'],
    ['restart', 'forbidden', 'Nie udało się odnowić sił LogiQ: brak uprawnień do zmiany workloadów w namespace ns. Sprawdź RBAC panelu.'],
    ['dismiss', 'confirm_mismatch', 'Nie udało się odprawić LogiQ: wpisana nazwa nie zgadza się z namespace ns.'],
    ['revive', 'network', 'Nie udało się wskrzesić api-old: brak połączenia z panelem.'],
    ['restart', 'whatever', 'Nie udało się odnowić sił LogiQ: API klastra nie odpowiada.'],
  ] as const)('%s / %s', (kind, error, want) => {
    expect(fail(kind, error)).toContain(want);
  });

  it('lists what changed before a partial failure', () => {
    expect(fail('dismiss', 'forbidden', ['deployment/logiq-api'])).toContain('Usunięto już: logiq-api.');
  });
});

describe('panel restart overlay', () => {
  it('marks replaced pods and recomputes effects', () => {
    const state = actionsReducer([], { type: 'start', record: record('revive') });
    const shown = withPanelRestarts(logiq, restartingPods(state));
    expect(shown.pods[0]?.effect?.reason).toBe('PanelRestart');
    expect(shown.effects).toEqual([{ kind: 'rising', severity: 'pending', reason: 'PanelRestart' }]);
    expect(withPanelRestarts(logiq, new Set())).toBe(logiq);
  });

  it('tracks busy characters', () => {
    const state = actionsReducer([], { type: 'start', record: record('restart') });
    expect(appBusy(state, logiq.id)).toBe(true);
    expect(appBusy(actionsReducer([], { type: 'start', record: record('revive') }), logiq.id)).toBe(false);
  });

  it('shows the result only during the navigation it belongs to', () => {
    const state = actionsReducer([], { type: 'start', record: record('revive', { visit: 3 }) });
    expect(currentRecord(state, 3)).toBeDefined();
    expect(currentRecord(state, 4)).toBeUndefined();
  });
});

it('uses creation time in pod keys', () => {
  expect(podKey({ name: 'a', createdAt: T0 })).not.toBe(podKey({ name: 'a', createdAt: T1 }));
});
