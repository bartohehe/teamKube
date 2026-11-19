import type { ActionRecord } from '../app/actions';
import { formatDate } from './format';
import { ui } from './pl';

const t = ui.actions;

/** "deployment/logiq-api" -> "logiq-api" */
export function objectName(ref: string): string {
  return ref.slice(ref.indexOf('/') + 1);
}

function list(refs: string[]): string {
  return refs.map(objectName).join(', ');
}

function reason(r: ActionRecord): string {
  const rs = t.reasons;
  switch (r.error) {
    case 'forbidden':
      switch (r.kind) {
        case 'revive':
          return rs.forbiddenPod(r.namespace);
        case 'restart':
          return rs.forbiddenRestart(r.namespace);
        case 'dismiss':
          return rs.forbiddenDismiss(r.namespace);
        case 'renew':
          return rs.forbiddenRenew(r.namespace);
      }
      break;
    case 'not_found':
      return r.kind === 'revive' ? rs.podGone : r.kind === 'renew' ? rs.certGone : rs.appGone;
    case 'conflict':
      return r.kind === 'renew' ? rs.certConflict : rs.conflict;
    case 'no_workloads':
      return r.kind === 'restart' ? rs.noRestartable : rs.noWorkloads;
    case 'confirm_mismatch':
      return rs.confirmMismatch(r.namespace);
    case 'orphan':
      return rs.orphan;
    case 'not_ready':
      return rs.notReady;
    case 'bad_origin':
      return rs.badOrigin;
    case 'network':
      return rs.network;
  }
  return rs.unavailable;
}

function verb(r: ActionRecord): string {
  switch (r.kind) {
    case 'revive':
      return t.verb.revive(r.pod ?? '');
    case 'renew':
      return t.verb.renew(r.host ?? '');
    default:
      return t.verb[r.kind](r.appName);
  }
}

/** What the message window says about an action, at any stage. */
export function actionMessage(r: ActionRecord, now = new Date()): string {
  const pod = r.pod ?? '';
  if (r.status === 'failed') {
    const partial = r.changed.length > 0 && (r.kind === 'restart' || r.kind === 'dismiss') ? t.partial[r.kind](list(r.changed)) : '';
    return t.failed(verb(r), reason(r)) + partial;
  }
  const done = r.status === 'done';
  switch (r.kind) {
    case 'revive':
      if (!done) return t.reviving(pod);
      if (r.orphan) return t.orphanRevived(pod);
      return t.revived(pod) + (r.healthyAfter ? t.revivedHealthy(r.appName) : '');
    case 'restart':
      return done ? t.restarted(r.appName) : t.restarting(r.appName);
    case 'dismiss':
      return done ? t.dismissed(r.appName, list(r.changed)) : t.dismissing(r.appName);
    case 'renew':
      if (!done) return t.renewing(r.host ?? '');
      return t.renewed(r.host ?? '', r.certUntil ? formatDate(new Date(r.certUntil), now) : '');
  }
}
