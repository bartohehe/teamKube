import { useCallback, useMemo, useState, type ReactNode } from 'react';
import { MessagesContext, type Messages } from './app/messages';
import { useScreen, type Screen } from './app/useScreen';
import { JourneyPanel } from './components/JourneyPanel';
import { MainMenu } from './components/MainMenu';
import { MessageWindow } from './components/MessageWindow';
import { CampScreen } from './screens/CampScreen';
import { LogScreen } from './screens/LogScreen';
import { MapScreen } from './screens/MapScreen';
import { PartyScreen } from './screens/PartyScreen';
import { ui } from './text/pl';

const screens: Record<Screen, () => ReactNode> = {
  party: () => <PartyScreen />,
  camp: () => <CampScreen />,
  map: () => <MapScreen />,
  log: () => <LogScreen />,
};

interface ActionMessage {
  text: string;
  /** The navigation (see useScreen) during which the result was reported. */
  visit: number;
}

/** The fixed frame: screen window, main menu, "W drodze" and messages. */
export function App() {
  const { screen, visit } = useScreen();
  const [action, setAction] = useState<ActionMessage | null>(null);

  const say = useCallback((text: string) => setAction({ text, visit }), [visit]);
  const messages = useMemo<Messages>(() => ({ say }), [say]);

  // An action result stays only until the user changes the screen; after
  // that the window goes back to describing the current screen.
  const result = action && action.visit === visit ? action.text : null;

  return (
    <MessagesContext.Provider value={messages}>
      <div className="page">
        <div className="frame">
          <main className="window screen">{screens[screen]()}</main>
          <aside className="aside">
            <MainMenu current={screen} subtitles={ui.menuSub} />
            <JourneyPanel uptimeMs={null} apps={null} pods={null} trouble={null} />
          </aside>
        </div>
        <MessageWindow text={result ?? ui.idleMessage[screen]} isResult={result != null} />
      </div>
    </MessagesContext.Provider>
  );
}
