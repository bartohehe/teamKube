import { useSyncExternalStore } from 'react';

/**
 * The phone layout applies below 600 px (DESIGN.md: "poniżej ok. 600 px").
 * CSS media queries cannot read custom properties, so the same width is
 * written in styles/phone.css; keep both in sync.
 */
export const PHONE_QUERY = '(max-width: 599.98px)';

function subscribe(onChange: () => void): () => void {
  const mq = window.matchMedia(PHONE_QUERY);
  mq.addEventListener('change', onChange);
  return () => mq.removeEventListener('change', onChange);
}

/**
 * Whether the phone layout is active. useSyncExternalStore reads the media
 * query during render and re-renders when the window crosses the width.
 */
export function usePhone(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => window.matchMedia(PHONE_QUERY).matches,
    () => false,
  );
}
