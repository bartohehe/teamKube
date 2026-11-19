import type { LiveStatus } from '../api/live';
import type { App, NodeView, Pod, Snapshot } from '../api/types';
import { effectText } from '../text/effects';
import { count, formatDaysUntil, formatSince } from '../text/format';
import { troubledPlaces } from '../text/log';
import { nouns, ui } from '../text/pl';
import type { Route } from './useScreen';

/**
 * What the message window says when it is not showing an action result:
 * a one-line answer to "is everything fine, and if not, what and where".
 */
export function idleMessage(route: Route, snapshot: Snapshot | undefined, status: LiveStatus, now = new Date()): string {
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
      return campMessage(snapshot, now);
    case 'map':
      return mapMessage(snapshot, now);
    case 'log':
      return ui.idle.log;
  }
}

/** The pod that needs attention first: a failure, else one starting too long. */
export function firstTrouble(snapshot: Snapshot): { app: App; pod: Pod } | undefined {
  const troubled: { app: App; pod: Pod }[] = [];
  for (const app of snapshot.apps) {
    for (const pod of app.pods) {
      if (pod.trouble && pod.effect) troubled.push({ app, pod });
    }
  }
  return troubled.find((t) => t.pod.effect?.severity === 'failed') ?? troubled[0];
}

function partyMessage(snapshot: Snapshot): string {
  if (snapshot.apps.length === 0) return ui.idle.partyEmpty;
  const first = firstTrouble(snapshot);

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

function campMessage(snapshot: Snapshot, now: Date): string {
  const nodes = snapshot.nodes;
  const since = (n: NodeView) => (n.since ? formatSince(new Date(n.since), now) : '');

  const down = nodes.find((n) => !n.ready);
  if (down) return ui.idle.campDown(down.name, since(down));

  const system = snapshot.system.find((p) => p.trouble && p.effect);
  if (system?.effect) return ui.idle.system(system.name, system.effect.reason);

  const only = nodes.length === 1 ? nodes[0] : undefined;
  if (!only) return ui.idle.campAll(count(nodes.length, nouns.node));

  let text = ui.idle.campOne(only.name, since(only));
  if (only.cpu && only.memory && only.cpu.of > 0 && only.memory.of > 0) {
    text += ui.idle.campStats(Math.round((100 * only.cpu.usage) / only.cpu.of), Math.round((100 * only.memory.usage) / only.memory.of));
  }
  return text + ui.idle.campFree;
}

function mapMessage(snapshot: Snapshot, now: Date): string {
  if (snapshot.places.length === 0) return ui.idle.mapEmpty;
  if (!snapshot.capabilities.certManager) return ui.idle.mapNoCerts;

  const worst = troubledPlaces(snapshot.places)[0];
  const cert = worst?.certificate;
  if (!worst || !cert) return ui.idle.mapAllValid;
  switch (cert.state) {
    case 'expired':
      return ui.idle.mapExpired(worst.host);
    case 'failing':
      return ui.idle.mapFailing(worst.host, cert.reason || 'Failed');
    default:
      return ui.idle.mapExpiring(worst.host, cert.notAfter ? formatDaysUntil(new Date(cert.notAfter), now) : '');
  }
}
