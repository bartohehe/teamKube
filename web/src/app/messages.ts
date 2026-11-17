import { createContext, useContext } from 'react';

/**
 * The message window is the only feedback channel (no toasts). Any component
 * reports an action result with `say(text)`; the window shows it with a
 * blinking ▼ until the user moves to another screen.
 */
export interface Messages {
  say: (text: string) => void;
}

export const MessagesContext = createContext<Messages | null>(null);

export function useMessages(): Messages {
  const ctx = useContext(MessagesContext);
  if (!ctx) throw new Error('useMessages must be used inside MessagesContext');
  return ctx;
}
