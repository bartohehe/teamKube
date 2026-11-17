import { useEffect, useState } from 'react';

export const SCREENS = ['party', 'camp', 'map', 'log'] as const;
export type Screen = (typeof SCREENS)[number];

/** URL fragment for a screen. Hash routing needs no server-side fallback. */
export function screenHref(screen: Screen): string {
  return `#/${screen}`;
}

/** Screen named in a URL fragment; unknown fragments open the party. */
export function parseScreen(hash: string): Screen {
  const name = hash.replace(/^#\/?/, '');
  return (SCREENS as readonly string[]).includes(name) ? (name as Screen) : 'party';
}

export interface ScreenState {
  screen: Screen;
  /**
   * Increases on every navigation. The message window uses it to drop an
   * action result once the user moves to another screen.
   */
  visit: number;
}

/** Current screen, kept in sync with location.hash. */
export function useScreen(): ScreenState {
  const [state, setState] = useState<ScreenState>(() => ({
    screen: parseScreen(window.location.hash),
    visit: 0,
  }));

  useEffect(() => {
    const onHashChange = () =>
      setState((prev) => ({ screen: parseScreen(window.location.hash), visit: prev.visit + 1 }));
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  return state;
}
