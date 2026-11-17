import { useEffect, useState } from 'react';

/** Screens reachable from the main menu. */
export const SCREENS = ['party', 'camp', 'map', 'log'] as const;
export type Screen = (typeof SCREENS)[number];

/** A place in the panel: a menu screen, or one character's card. */
export type Route = { screen: Screen } | { screen: 'hero'; appId: string };

const HERO_PREFIX = 'app/';

/** URL fragment for a screen. Hash routing needs no server-side fallback. */
export function screenHref(screen: Screen): string {
  return `#/${screen}`;
}

/** URL fragment for a character card; appId is "<namespace>/<key>". */
export function heroHref(appId: string): string {
  return `#/${HERO_PREFIX}${appId}`;
}

/** Route named in a URL fragment; unknown fragments open the party. */
export function parseRoute(hash: string): Route {
  const path = decodeURI(hash.replace(/^#\/?/, ''));
  if (path.startsWith(HERO_PREFIX) && path.length > HERO_PREFIX.length) {
    return { screen: 'hero', appId: path.slice(HERO_PREFIX.length) };
  }
  return { screen: (SCREENS as readonly string[]).includes(path) ? (path as Screen) : 'party' };
}

/** The menu entry to mark as current: a card belongs to the party. */
export function menuScreen(route: Route): Screen {
  return route.screen === 'hero' ? 'party' : route.screen;
}

export interface RouteState {
  route: Route;
  /**
   * Increases on every navigation. The message window uses it to drop an
   * action result once the user moves to another screen.
   */
  visit: number;
}

/** Current route, kept in sync with location.hash. */
export function useRoute(): RouteState {
  const [state, setState] = useState<RouteState>(() => ({
    route: parseRoute(window.location.hash),
    visit: 0,
  }));

  useEffect(() => {
    const onHashChange = () =>
      setState((prev) => ({ route: parseRoute(window.location.hash), visit: prev.visit + 1 }));
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  return state;
}

/** Navigate to a URL fragment, e.g. heroHref(id). */
export function go(href: string): void {
  window.location.hash = href;
}
