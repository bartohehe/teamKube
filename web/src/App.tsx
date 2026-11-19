import { useLiveSnapshot } from './api/live';
import type { Snapshot } from './api/types';
import { currentRecord, podKey, restartingPods } from './app/actions';
import { firstTrouble, idleMessage } from './app/idleMessage';
import { ActionsContext, useActions, type ActionsApi } from './app/useActions';
import { usePhone } from './app/usePhone';
import { useNow } from './app/useNow';
import { go, heroHref, menuScreen, useRoute, type Route, type Screen } from './app/useScreen';
import { BottomNav } from './components/BottomNav';
import { JourneyPanel } from './components/JourneyPanel';
import { MainMenu } from './components/MainMenu';
import { MessageWindow, type QuickAction } from './components/MessageWindow';
import { CampScreen } from './screens/CampScreen';
import { HeroScreen } from './screens/HeroScreen';
import { LogScreen } from './screens/LogScreen';
import { MapScreen } from './screens/MapScreen';
import { PartyScreen } from './screens/PartyScreen';
import { actionMessage } from './text/actions';
import { count } from './text/format';
import { nouns, ui } from './text/pl';

interface AppProps {
  onLogout: () => void;
}

/** The fixed frame: screen window, main menu, "W drodze" and messages. */
export function App({ onLogout }: AppProps) {
  const { route, visit } = useRoute();
  const actions = useActions(visit);
  const { snapshot, status } = useLiveSnapshot(actions.onSnapshot);
  const now = useNow();
  const phone = usePhone();

  // The message window shows the latest action of this navigation (its
  // result blinks), otherwise it describes the current screen.
  const record = currentRecord(actions.records, visit);
  const journey = snapshot?.journey;
  const message = record ? actionMessage(record) : idleMessage(route, snapshot, status, now);

  if (phone) {
    // Phone (DruzynaTelefon): screen window that scrolls inside, the
    // message window above a bottom bar with the four screens.
    const quick = !record && route.screen === 'party' ? quickActions(snapshot, actions) : undefined;
    const first = quick && snapshot ? firstTrouble(snapshot) : undefined;
    // With buttons under it, the message only needs to say what happened.
    const phoneMessage = first?.pod.effect ? shortFailure(first.pod.name, first.app.name, first.pod.effect.reason) : message;
    return (
      <ActionsContext.Provider value={actions}>
        <div className="page page--phone">
          <main className="window screen">{renderScreen(route, snapshot, now, phone, onLogout)}</main>
          <MessageWindow
            text={phoneMessage}
            isResult={record != null}
            actions={quick}
          />
          <BottomNav current={menuScreen(route)} />
        </div>
      </ActionsContext.Provider>
    );
  }

  return (
    <ActionsContext.Provider value={actions}>
      <div className="page">
        <div className="frame">
          <main className="window screen">{renderScreen(route, snapshot, now, phone, onLogout)}</main>
          <aside className="aside">
            <MainMenu current={menuScreen(route)} subtitles={menuSubtitles(snapshot)} onLogout={onLogout} />
            <JourneyPanel
              uptimeMs={journey?.since ? now.getTime() - new Date(journey.since).getTime() : null}
              apps={journey?.apps ?? null}
              pods={journey?.pods ?? null}
              trouble={journey?.trouble ?? null}
            />
          </aside>
        </div>
        <MessageWindow text={message} isResult={record != null} />
      </div>
    </ActionsContext.Provider>
  );
}

function shortFailure(pod: string, app: string, reason: string): string {
  return reason === 'CrashLoopBackOff' ? ui.idle.crashLoopShort(pod, app) : ui.idle.failedShort(pod, app, reason);
}

/**
 * Phone shortcuts for the pod that needs attention first, as in the
 * prototype: Wskrześ it right away (pods without an owner go through the
 * card and its warning dialog), or open its card to read the log.
 */
function quickActions(snapshot: Snapshot | undefined, actions: ActionsApi): QuickAction[] | undefined {
  const first = snapshot ? firstTrouble(snapshot) : undefined;
  if (!first || first.pod.effect?.severity !== 'failed') return undefined;
  const { app, pod } = first;
  const busy = restartingPods(actions.records).has(podKey(pod));
  return [
    {
      label: ui.actions.revive,
      disabled: busy,
      onClick: () => (pod.owned ? actions.revive(app, pod) : go(heroHref(app.id))),
    },
    { label: ui.menu.log, onClick: () => go(heroHref(app.id)) },
  ];
}

function renderScreen(route: Route, snapshot: Snapshot | undefined, now: Date, phone: boolean, onLogout: () => void) {
  switch (route.screen) {
    case 'party':
      return <PartyScreen snapshot={snapshot} now={now} phone={phone} />;
    case 'hero':
      // key: a different character starts with fresh local state.
      return <HeroScreen key={route.appId} appId={route.appId} snapshot={snapshot} now={now} />;
    case 'camp':
      return <CampScreen snapshot={snapshot} now={now} onLogout={phone ? onLogout : undefined} />;
    case 'map':
      return <MapScreen snapshot={snapshot} now={now} />;
    case 'log':
      return <LogScreen snapshot={snapshot} now={now} />;
  }
}

function menuSubtitles(snapshot: Snapshot | undefined): Partial<Record<Screen, string>> {
  const subs: Partial<Record<Screen, string>> = { map: ui.menuSub.map, log: ui.menuSub.log };
  if (snapshot) {
    const { apps, nodes } = snapshot.journey;
    subs.party = count(apps, nouns.app);
    subs.camp = nodes === 1 ? ui.menuSub.campOneNode : count(nodes, nouns.node);
  }
  return subs;
}
