import { useQuery } from '@tanstack/react-query';

/** Query key of the session state. */
export const sessionKey = ['session'] as const;

/**
 * Fired on window when any API call answers 401: the session expired or
 * was ended elsewhere. The app then shows the login screen.
 */
export const UNAUTHORIZED_EVENT = 'teamkube:unauthorized';

export function reportUnauthorized(): void {
  window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
}

interface SessionState {
  authenticated: boolean;
}

async function fetchSession(): Promise<SessionState> {
  const res = await fetch('/api/session', { headers: { Accept: 'application/json' } });
  if (!res.ok) throw new Error(`session: HTTP ${res.status}`);
  return (await res.json()) as SessionState;
}

/** Whether this browser has a session. */
export function useSession() {
  return useQuery({ queryKey: sessionKey, queryFn: fetchSession, staleTime: Infinity, retry: true });
}

/** A failed login: "bad_password", "too_many_attempts" or "network". */
export class LoginError extends Error {
  constructor(
    readonly code: string,
    /** Seconds to wait, for too_many_attempts. */
    readonly retryAfter = 0,
  ) {
    super(code);
  }
}

export async function login(password: string): Promise<void> {
  let res: Response;
  try {
    res = await fetch('/api/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ password }),
    });
  } catch {
    throw new LoginError('network');
  }
  if (res.ok) return;
  const data = (await res.json().catch(() => ({}))) as { error?: string; retryAfter?: number };
  throw new LoginError(data.error ?? 'unavailable', data.retryAfter ?? 0);
}

export async function logout(): Promise<void> {
  await fetch('/api/logout', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' }).catch(
    () => undefined,
  );
}

/** Asks the server whether the session still exists; reports it if not. */
export async function checkSession(): Promise<void> {
  try {
    const s = await fetchSession();
    if (!s.authenticated) reportUnauthorized();
  } catch {
    // The panel is unreachable; the live view already says so.
  }
}
