import type { ActionRecord } from '../app/actions';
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
      return r.kind === 'revive'
        ? rs.forbiddenPod(r.namespace)
        : r.kind === 'restart'
          ? rs.forbiddenRestart(r.namespace)
          : rs.forbiddenDismiss(r.namespace);
    case 'not_found':
      return r.kind === 'revive' ? rs.podGone : rs.appGone;
    case 'conflict':
      return rs.conflict;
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
    default:
      return rs.unavailable;
  }
}

/** What the message window says about an action, at any stage. */
export function actionMessage(r: ActionRecord): string {
  const pod = r.pod ?? '';
  if (r.status === 'failed') {
    const verb = r.kind === 'revive' ? t.verb.revive(pod) : t.verb[r.kind](r.appName);
    const partial = r.changed.length > 0 && r.kind !== 'revive' ? t.partial[r.kind](list(r.changed)) : '';
    return t.failed(verb, reason(r)) + partial;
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
  }
}
