import { useQueryClient } from '@tanstack/react-query';
import { createContext, useCallback, useContext, useMemo, useReducer, useRef } from 'react';
import { ActionError, dismissApp, renewCertificate, restartApp, revivePod, type ActionResult } from '../api/actions';
import { snapshotKey } from '../api/live';
import type { App, Place, Pod, Snapshot } from '../api/types';
import { actionsReducer, podKey, replacedBy, type ActionKind, type ActionRecord } from './actions';
import { go, screenHref } from './useScreen';

/** What screens can do with actions. */
export interface ActionsApi {
  records: ActionRecord[];
  revive: (app: App, pod: Pod) => void;
  restart: (app: App) => void;
  /** Resolves true when the workloads were deleted. */
  dismiss: (app: App, confirm: string) => Promise<boolean>;
  /** Odnów ochronę for the certificate behind a place. */
  renew: (place: Place) => void;
  /** Feed every new snapshot here so running actions can finish. */
  onSnapshot: (snapshot: Snapshot) => void;
}

export const ActionsContext = createContext<ActionsApi | null>(null);

export function useActionsApi(): ActionsApi {
  const ctx = useContext(ActionsContext);
  if (!ctx) throw new Error('useActionsApi must be used inside ActionsContext');
  return ctx;
}

/** The parts of a record that depend on what the action targets. */
type Target = Pick<ActionRecord, 'appId' | 'appName' | 'namespace' | 'pod' | 'orphan' | 'host' | 'certBefore' | 'replaced' | 'existing'>;

function appTarget(kind: ActionKind, app: App, pod?: Pod): Target {
  return {
    appId: app.id,
    appName: app.name,
    namespace: app.namespace,
    pod: pod?.name,
    orphan: pod ? !pod.owned : undefined,
    replaced: replacedBy(kind, app, pod),
    existing: app.pods.map(podKey),
  };
}

/**
 * Action state for the whole app. Results go to the message window (the
 * only feedback channel); `visit` ties each result to the current screen.
 */
export function useActions(visit: number): ActionsApi {
  const [records, dispatch] = useReducer(actionsReducer, []);
  const queryClient = useQueryClient();
  const nextId = useRef(1);

  const execute = useCallback(
    (kind: ActionKind, target: Target, call: () => Promise<ActionResult>): Promise<boolean> => {
      const id = nextId.current++;
      dispatch({ type: 'start', record: { id, kind, ...target, status: 'sending', changed: [], visit } });
      return call().then(
        (res) => {
          const snapshot = queryClient.getQueryData<Snapshot>(snapshotKey);
          dispatch({ type: 'accepted', id, changed: res.changed, snapshot });
          return true;
        },
        (err: unknown) => {
          const e = err instanceof ActionError ? err : new ActionError('unavailable');
          dispatch({ type: 'failed', id, error: e.code, changed: e.changed });
          return false;
        },
      );
    },
    [queryClient, visit],
  );

  const revive = useCallback(
    (app: App, pod: Pod) => {
      void execute('revive', appTarget('revive', app, pod), () => revivePod(pod.namespace, pod.name, !pod.owned));
    },
    [execute],
  );

  const restart = useCallback(
    (app: App) => {
      void execute('restart', appTarget('restart', app), () => restartApp(app.namespace, app.key));
    },
    [execute],
  );

  const dismiss = useCallback(
    async (app: App, confirm: string) => {
      const ok = await execute('dismiss', appTarget('dismiss', app), () => dismissApp(app.namespace, app.key, confirm));
      // The character is gone: back to the party, keeping the result in
      // the message window.
      if (ok) go(screenHref('party'), { keepMessage: true });
      return ok;
    },
    [execute],
  );

  const renew = useCallback(
    (place: Place) => {
      const cert = place.certificate;
      if (!cert) return;
      const target: Target = {
        appId: place.appId,
        appName: place.appName,
        namespace: cert.namespace,
        host: place.host,
        certBefore: cert.notAfter,
        replaced: [],
        existing: [],
      };
      void execute('renew', target, () => renewCertificate(cert.namespace, cert.name));
    },
    [execute],
  );

  const onSnapshot = useCallback((snapshot: Snapshot) => dispatch({ type: 'snapshot', snapshot }), []);

  return useMemo(
    () => ({ records, revive, restart, dismiss, renew, onSnapshot }),
    [records, revive, restart, dismiss, renew, onSnapshot],
  );
}
