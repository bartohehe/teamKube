import { useLiveSnapshot } from './api/live';
import type { Snapshot } from './api/types';
import { currentRecord } from './app/actions';
import { idleMessage } from './app/idleMessage';
import { ActionsContext, useActions } from './app/useActions';
import { useNow } from './app/useNow';
import { menuScreen, useRoute, type Route, type Screen } from './app/useScreen';
import { JourneyPanel } from './components/JourneyPanel';
import { MainMenu } from './components/MainMenu';
import { MessageWindow } from './components/MessageWindow';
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

  // The message window shows the latest action of this navigation (its
  // result blinks), otherwise it describes the current screen.
  const record = currentRecord(actions.records, visit);
  const journey = snapshot?.journey;

  return (
    <ActionsContext.Provider value={actions}>
      <div className="page">
        <div className="frame">
          <main className="window screen">{renderScreen(route, snapshot, now)}</main>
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
        <MessageWindow
          text={record ? actionMessage(record) : idleMessage(route, snapshot, status, now)}
          isResult={record != null}
        />
      </div>
    </ActionsContext.Provider>
  );
}

function renderScreen(route: Route, snapshot: Snapshot | undefined, now: Date) {
  switch (route.screen) {
    case 'party':
      return <PartyScreen snapshot={snapshot} now={now} />;
    case 'hero':
      // key: a different character starts with fresh local state.
      return <HeroScreen key={route.appId} appId={route.appId} snapshot={snapshot} now={now} />;
    case 'camp':
      return <CampScreen snapshot={snapshot} now={now} />;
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
