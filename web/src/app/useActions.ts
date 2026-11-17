import { useQueryClient } from '@tanstack/react-query';
import { createContext, useCallback, useContext, useMemo, useReducer, useRef } from 'react';
import { ActionError, dismissApp, restartApp, revivePod, type ActionResult } from '../api/actions';
import { snapshotKey } from '../api/live';
import type { App, Pod, Snapshot } from '../api/types';
import { actionsReducer, podKey, replacedBy, type ActionKind, type ActionRecord } from './actions';
import { go, screenHref } from './useScreen';

/** What screens can do with actions. */
export interface ActionsApi {
  records: ActionRecord[];
  revive: (app: App, pod: Pod) => void;
  restart: (app: App) => void;
  /** Resolves true when the workloads were deleted. */
  dismiss: (app: App, confirm: string) => Promise<boolean>;
  /** Feed every new snapshot here so running actions can finish. */
  onSnapshot: (snapshot: Snapshot) => void;
}

export const ActionsContext = createContext<ActionsApi | null>(null);

export function useActionsApi(): ActionsApi {
  const ctx = useContext(ActionsContext);
  if (!ctx) throw new Error('useActionsApi must be used inside ActionsContext');
  return ctx;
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
    (kind: ActionKind, app: App, call: () => Promise<ActionResult>, pod?: Pod): Promise<boolean> => {
      const id = nextId.current++;
      dispatch({
        type: 'start',
        record: {
          id,
          kind,
          appId: app.id,
          appName: app.name,
          namespace: app.namespace,
          pod: pod?.name,
          orphan: pod ? !pod.owned : undefined,
          replaced: replacedBy(kind, app, pod),
          existing: app.pods.map(podKey),
          status: 'sending',
          changed: [],
          visit,
        },
      });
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
      void execute('revive', app, () => revivePod(pod.namespace, pod.name, !pod.owned), pod);
    },
    [execute],
  );

  const restart = useCallback(
    (app: App) => {
      void execute('restart', app, () => restartApp(app.namespace, app.key));
    },
    [execute],
  );

  const dismiss = useCallback(
    async (app: App, confirm: string) => {
      const ok = await execute('dismiss', app, () => dismissApp(app.namespace, app.key, confirm));
      // The character is gone: back to the party, keeping the result in
      // the message window.
      if (ok) go(screenHref('party'), { keepMessage: true });
      return ok;
    },
    [execute],
  );

  const onSnapshot = useCallback((snapshot: Snapshot) => dispatch({ type: 'snapshot', snapshot }), []);

  return useMemo(() => ({ records, revive, restart, dismiss, onSnapshot }), [records, revive, restart, dismiss, onSnapshot]);
}
