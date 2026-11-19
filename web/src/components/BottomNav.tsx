import { SCREENS, screenHref, type Screen } from '../app/useScreen';
import { ui } from '../text/pl';

/**
 * The main menu on a phone: four buttons in a bar at the bottom of the
 * screen (DESIGN.md, "Układ"). The active one is drawn like an active
 * pixel button: cursor yellow with dark text.
 */
export function BottomNav({ current }: { current: Screen }) {
  return (
    <nav className="window bottom-nav" aria-label={ui.menu.label}>
      {SCREENS.map((screen) => (
        <a
          key={screen}
          className="bottom-nav__tab"
          href={screenHref(screen)}
          aria-current={screen === current ? 'page' : undefined}
        >
          {ui.menu[screen]}
        </a>
      ))}
    </nav>
  );
}
