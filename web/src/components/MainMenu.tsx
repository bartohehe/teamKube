import { SCREENS, screenHref, type Screen } from '../app/useScreen';
import { ui } from '../text/pl';

interface MainMenuProps {
  current: Screen;
  /** Subtitle under each entry; screens without one show only the title. */
  subtitles: Partial<Record<Screen, string>>;
}

/** Main menu: one command per screen, the active one marked with ▶. */
export function MainMenu({ current, subtitles }: MainMenuProps) {
  return (
    <nav className="window menu" aria-label={ui.menu.label}>
      {SCREENS.map((screen) => {
        const sub = subtitles[screen];
        return (
          <a
            key={screen}
            className="cmd"
            href={screenHref(screen)}
            aria-current={screen === current ? 'page' : undefined}
          >
            <span className="cmd__title">{ui.menu[screen]}</span>
            {sub && <span className="cmd__sub">{sub}</span>}
          </a>
        );
      })}
    </nav>
  );
}
