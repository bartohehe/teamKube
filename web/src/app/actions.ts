/**
 * State of actions started from the panel, kept as a list of records.
 *
 * An action has a short HTTP part (sending → running, or failed) and a
 * longer cluster part: pods are replaced over the following seconds. Each
 * new snapshot is checked against the record to decide when the action is
 * really done, so "Wszystkie pody działają" is only said when it is true.
 * Everything here is pure, so it is tested without React.
 */
import type { App, Effect, Pod, Snapshot } from '../api/types';

export type ActionKind = 'revive' | 'restart' | 'dismiss' | 'renew';
export type ActionStatus = 'sending' | 'running' | 'done' | 'failed';

export interface ActionRecord {
  id: number;
  kind: ActionKind;
  appId: string;
  appName: string;
  namespace: string;
  /** Wskrześ: the pod. */
  pod?: string;
  /** Odnów ochronę: the host, and the certificate's end before and after. */
  host?: string;
  certBefore?: string | null;
  certUntil?: string | null;
  /** Wskrześ of a pod without a controller: it will not come back. */
  orphan?: boolean;
  /** Pods (podKey) this action replaces; shown as "restart z panelu". */
  replaced: string[];
  /** Every pod (podKey) of the character when the action started. */
  existing: string[];
  status: ActionStatus;
  error?: string;
  /** Objects changed, also on partial failure. */
  changed: string[];
  /** The character was fully healthy when the action completed. */
  healthyAfter?: boolean;
  /** Navigation the result belongs to (see useRoute). */
  visit: number;
}

export type ActionMsg =
  | { type: 'start'; record: ActionRecord }
  | { type: 'accepted'; id: number; changed: string[]; snapshot: Snapshot | undefined }
  | { type: 'failed'; id: number; error: string; changed: string[] }
  | { type: 'snapshot'; snapshot: Snapshot };

/** Older records are dropped beyond this many. */
const KEEP = 20;

/**
 * A pod's identity across time: StatefulSet pods come back under the same
 * name, so the creation time is part of the key.
 */
export function podKey(pod: Pick<Pod, 'name' | 'createdAt'>): string {
  return `${pod.name}@${pod.createdAt}`;
}

/** Pods that count for HP (completed CronJob pods do not). */
function active(pods: Pod[]): Pod[] {
  return pods.filter((p) => p.effect?.kind !== 'resting');
}

/** Pods an action on `app` will replace. */
export function replacedBy(kind: ActionKind, app: App, pod?: Pod): string[] {
  if (kind === 'revive') return pod ? [podKey(pod)] : [];
  // A rollout restart replaces pods that have a controller; bare pods stay.
  if (kind === 'restart') return active(app.pods).filter((p) => p.owned).map(podKey);
  return [];
}

/** Whether the cluster finished what the action started. */
export function isComplete(record: ActionRecord, snapshot: Snapshot): boolean {
  if (record.kind === 'renew') {
    const cert = snapshot.places.find((p) => p.host === record.host)?.certificate;
    // Done once cert-manager stored a new certificate that is valid.
    return !cert || (cert.notAfter !== record.certBefore && cert.state === 'valid');
  }
  const app = snapshot.apps.find((a) => a.id === record.appId);
  if (!app) return true; // the character is gone: nothing left to wait for
  const keys = new Set(app.pods.map(podKey));
  if (record.replaced.some((k) => keys.has(k))) return false;
  if (record.orphan) return true;

  const existing = new Set(record.existing);
  const fresh = active(app.pods).filter((p) => !existing.has(podKey(p)));
  // revive: a replacement is up. Other new pods (another rollout, say) do
  // not hold the result back.
  if (record.kind === 'revive') return fresh.some((p) => p.ready);
  // restart: every pod of the character runs again.
  const pods = active(app.pods);
  return pods.length > 0 && pods.every((p) => p.ready);
}

function settle(record: ActionRecord, snapshot: Snapshot | undefined): ActionRecord {
  if (record.status !== 'running' || !snapshot || !isComplete(record, snapshot)) return record;
  const app = snapshot.apps.find((a) => a.id === record.appId);
  const healthyAfter = !!app && app.hp.total > 0 && app.hp.ready === app.hp.total && app.effects.length === 0;
  const certUntil = snapshot.places.find((p) => p.host === record.host)?.certificate?.notAfter ?? null;
  return { ...record, status: 'done', healthyAfter, certUntil };
}

export function actionsReducer(state: ActionRecord[], msg: ActionMsg): ActionRecord[] {
  switch (msg.type) {
    case 'start':
      return [...state, msg.record].slice(-KEEP);
    case 'accepted':
      return state.map((r) => {
        if (r.id !== msg.id) return r;
        // Odpraw is complete as soon as the server deleted the workloads.
        if (r.kind === 'dismiss') return { ...r, status: 'done', changed: msg.changed };
        return settle({ ...r, status: 'running', changed: msg.changed }, msg.snapshot);
      });
    case 'failed':
      return state.map((r) => (r.id === msg.id ? { ...r, status: 'failed', error: msg.error, changed: msg.changed } : r));
    case 'snapshot': {
      let changed = false;
      const next = state.map((r) => {
        const s = settle(r, msg.snapshot);
        if (s !== r) changed = true;
        return s;
      });
      // Returning the same array tells React nothing changed.
      return changed ? next : state;
    }
  }
}

const inFlight = (r: ActionRecord) => r.status === 'sending' || r.status === 'running';

/** Pod keys currently being replaced by the panel. */
export function restartingPods(records: ActionRecord[]): Set<string> {
  return new Set(records.filter(inFlight).flatMap((r) => r.replaced));
}

/** Whether a whole-character action is in flight for appId. */
export function appBusy(records: ActionRecord[], appId: string): boolean {
  return records.some((r) => inFlight(r) && r.appId === appId && (r.kind === 'restart' || r.kind === 'dismiss'));
}

/** Whether Odnów ochronę is in flight for host. */
export function renewBusy(records: ActionRecord[], host: string): boolean {
  return records.some((r) => inFlight(r) && r.kind === 'renew' && r.host === host);
}

/** Reason marking a pod restarted from the panel ("Wstaje: restart z panelu"). */
export const PANEL_RESTART = 'PanelRestart';

const panelEffect: Effect = { kind: 'rising', severity: 'pending', reason: PANEL_RESTART };
const rank = { failed: 0, pending: 1, stopped: 2 } as const;

/**
 * The character as the panel should draw it: pods being replaced from the
 * panel show "Wstaje: restart z panelu" instead of their old state.
 */
export function withPanelRestarts(app: App, restarting: Set<string>): App {
  if (!app.pods.some((p) => restarting.has(podKey(p)))) return app;
  const pods = app.pods.map((p) => (restarting.has(podKey(p)) ? { ...p, effect: panelEffect, ready: false } : p));
  const seen = new Set<string>();
  const effects = active(pods)
    .flatMap((p) => (p.effect ? [p.effect] : []))
    .filter((e) => {
      const k = `${e.kind}:${e.reason}`;
      if (seen.has(k)) return false;
      seen.add(k);
      return true;
    })
    .sort((a, b) => rank[a.severity] - rank[b.severity]);
  return { ...app, pods, effects };
}

/** The latest action that belongs to the current navigation, if any. */
export function currentRecord(records: ActionRecord[], visit: number): ActionRecord | undefined {
  const last = records[records.length - 1];
  return last && last.visit === visit ? last : undefined;
}
