import { useCallback, useMemo, useState } from 'react';
import { useLiveSnapshot } from './api/live';
import type { Snapshot } from './api/types';
import { idleMessage } from './app/idleMessage';
import { MessagesContext, type Messages } from './app/messages';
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
import { count } from './text/format';
import { nouns, ui } from './text/pl';

interface ActionMessage {
  text: string;
  /** The navigation (see useRoute) during which the result was reported. */
  visit: number;
}

/** The fixed frame: screen window, main menu, "W drodze" and messages. */
export function App() {
  const { route, visit } = useRoute();
  const { snapshot, status } = useLiveSnapshot();
  const now = useNow();
  const [action, setAction] = useState<ActionMessage | null>(null);

  const say = useCallback((text: string) => setAction({ text, visit }), [visit]);
  const messages = useMemo<Messages>(() => ({ say }), [say]);

  // An action result stays only until the user changes the screen; after
  // that the window goes back to describing the current screen.
  const result = action && action.visit === visit ? action.text : null;
  const journey = snapshot?.journey;

  return (
    <MessagesContext.Provider value={messages}>
      <div className="page">
        <div className="frame">
          <main className="window screen">{renderScreen(route, snapshot, now)}</main>
          <aside className="aside">
            <MainMenu current={menuScreen(route)} subtitles={menuSubtitles(snapshot)} />
            <JourneyPanel
              uptimeMs={journey?.since ? now.getTime() - new Date(journey.since).getTime() : null}
              apps={journey?.apps ?? null}
              pods={journey?.pods ?? null}
              trouble={journey?.trouble ?? null}
            />
          </aside>
        </div>
        <MessageWindow text={result ?? idleMessage(route, snapshot, status)} isResult={result != null} />
      </div>
    </MessagesContext.Provider>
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
      return <CampScreen />;
    case 'map':
      return <MapScreen />;
    case 'log':
      return <LogScreen />;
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
