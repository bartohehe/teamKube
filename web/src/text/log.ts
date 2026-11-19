import type { CertView, LogEntry, Place } from '../api/types';
import { objectName } from './actions';
import { formatDate, formatDaysUntil } from './format';
import { ui } from './pl';

const t = ui.log;

/** A log line as two strings: the sentence and its detail. */
export interface LogLine {
  text: string;
  detail: string;
}

function list(refs: string[]): string {
  return refs.map(objectName).join(', ');
}

/** Phrases a log entry. Raw Kubernetes notes go into the detail. */
export function logLine(e: LogEntry): LogLine {
  const name = objectName(e.object);
  const app = e.appName || name;
  switch (e.kind) {
    case 'promoted':
      return { text: t.promoted(app, e.level), detail: t.promotedDetail(e.object) };
    case 'renewed':
      return { text: t.renewed(app), detail: t.renewedDetail(e.object) };
    case 'crashed':
      return { text: t.crashed(name, e.count), detail: e.note || e.reason };
    case 'noEquipment':
      return { text: t.noEquipment(name), detail: e.note || e.reason };
    case 'rising':
      return { text: t.rising(name), detail: e.note };
    case 'noRoom':
      return { text: t.noRoom(name), detail: e.note };
    case 'unhealthy':
      return { text: t.unhealthy(name), detail: e.note };
    case 'nodeReady':
      return { text: t.nodeReady(e.node), detail: e.object };
    case 'nodeNotReady':
      return { text: t.nodeNotReady(e.node), detail: e.object };
    case 'nodeJoined':
      return { text: t.nodeJoined(e.node), detail: e.object };
    case 'nodeRebooted':
      return { text: t.nodeRebooted(e.node), detail: e.note };
    case 'certIssued':
      return { text: t.certIssued(name), detail: e.note };
    case 'warning':
      return { text: t.warning(e.object, e.reason), detail: e.note };
    case 'action':
      return actionLine(e, app, name);
  }
}

function actionLine(e: LogEntry, app: string, target: string): LogLine {
  let text: string;
  let detail: string;
  switch (e.action) {
    case 'revive':
      text = t.revived(target);
      detail = t.revivedDetail;
      break;
    case 'restart':
      text = t.restarted(app);
      detail = t.restartedDetail(list(e.changed));
      break;
    case 'dismiss':
      text = t.dismissed(app);
      detail = t.dismissedDetail(list(e.changed));
      break;
    default:
      text = t.certRenewed(target);
      detail = t.fromPanel;
  }
  if (e.severity === 'failed') return { text: t.actionFailed(text), detail: t.errorDetail(e.error) };
  return { text, detail };
}

/** How a certificate shows as Ochrona. */
export interface CertLine {
  text: string;
  /** ok: plain green text; pending / failed: an effect chip. */
  tone: 'ok' | 'pending' | 'failed';
  /** Whether "Odnów ochronę" is offered. */
  renewable: boolean;
}

export function certLine(c: CertView, now: Date): CertLine {
  const m = ui.map;
  const until = c.notAfter ? new Date(c.notAfter) : null;
  switch (c.state) {
    case 'valid':
      return { text: m.certValid(until ? formatDate(until, now) : ''), tone: 'ok', renewable: false };
    case 'expiring':
      return { text: m.certExpiring(until ? formatDaysUntil(until, now) : ''), tone: 'pending', renewable: true };
    case 'expired':
      return { text: m.certExpired, tone: 'failed', renewable: true };
    case 'failing':
      return { text: m.certFailing(c.reason || 'Failed'), tone: 'failed', renewable: true };
    case 'pending':
      return { text: m.certPending, tone: 'pending', renewable: false };
  }
}

/** Places whose protection needs attention, worst first. */
export function troubledPlaces(places: Place[]): Place[] {
  const rank = { expired: 0, failing: 1, expiring: 2 } as Record<string, number>;
  return places
    .filter((p) => p.certificate && p.certificate.state in rank)
    .sort((a, b) => (rank[a.certificate!.state] ?? 9) - (rank[b.certificate!.state] ?? 9));
}
