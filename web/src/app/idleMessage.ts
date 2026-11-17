import type { LiveStatus } from '../api/live';
import type { App, Pod, Snapshot } from '../api/types';
import { effectText } from '../text/effects';
import { ui } from '../text/pl';
import type { Route } from './useScreen';

/**
 * What the message window says when it is not showing an action result:
 * a one-line answer to "is everything fine, and if not, what and where".
 */
export function idleMessage(route: Route, snapshot: Snapshot | undefined, status: LiveStatus): string {
  if (!snapshot) return ui.idle.connecting;
  if (status === 'offline') return ui.idle.offline;

  switch (route.screen) {
    case 'party':
      return partyMessage(snapshot);
    case 'hero': {
      const app = snapshot.apps.find((a) => a.id === route.appId);
      if (!app) return ui.idle.heroMissing;
      const worst = app.effects[0];
      return worst ? ui.idle.heroTrouble(app.name, effectText(worst)) : ui.idle.heroHealthy(app.name);
    }
    case 'camp':
      return ui.idle.camp;
    case 'map':
      return ui.idle.map;
    case 'log':
      return ui.idle.log;
  }
}

function partyMessage(snapshot: Snapshot): string {
  if (snapshot.apps.length === 0) return ui.idle.partyEmpty;

  // Failures first, then pods that have been starting for too long.
  const troubled: { app: App; pod: Pod }[] = [];
  for (const app of snapshot.apps) {
    for (const pod of app.pods) {
      if (pod.trouble && pod.effect) troubled.push({ app, pod });
    }
  }
  const failed = troubled.find((t) => t.pod.effect?.severity === 'failed');
  const first = failed ?? troubled[0];

  if (first?.pod.effect) {
    const { app, pod } = first;
    const effect = first.pod.effect;
    if (effect.severity === 'failed') {
      return effect.reason === 'CrashLoopBackOff'
        ? ui.idle.crashLoop(pod.name, app.name)
        : ui.idle.failed(pod.name, app.name, effect.reason);
    }
    return effect.kind === 'noRoom' ? ui.idle.noRoom(pod.name, app.name) : ui.idle.rising(pod.name, app.name);
  }

  const system = snapshot.system.find((p) => p.trouble && p.effect);
  if (system?.effect) return ui.idle.system(system.name, system.effect.reason);

  return ui.idle.partyHealthy;
}
