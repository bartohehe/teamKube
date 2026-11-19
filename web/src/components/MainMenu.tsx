import { SCREENS, screenHref, type Screen } from '../app/useScreen';
import { ui } from '../text/pl';

interface MainMenuProps {
  current: Screen;
  /** Subtitle under each entry; screens without one show only the title. */
  subtitles: Partial<Record<Screen, string>>;
  onLogout: () => void;
}

/** Main menu: one command per screen, the active one marked with ▶. */
export function MainMenu({ current, subtitles, onLogout }: MainMenuProps) {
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
      <button type="button" className="cmd menu__logout" onClick={onLogout}>
        <span className="cmd__title">{ui.logout.title}</span>
        <span className="cmd__sub">{ui.logout.sub}</span>
      </button>
    </nav>
  );
}
