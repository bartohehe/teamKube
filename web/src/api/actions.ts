import { reportUnauthorized } from './session';

/** Calls to the action endpoints (POST, JSON). See internal/server/actions.go. */

export interface ActionResult {
  /** Server time of the action (RFC 3339). */
  at: string;
  /** Changed objects, e.g. "deployment/logiq-api". */
  changed: string[];
}

/** A failed action: a code from the server, or "network". */
export class ActionError extends Error {
  constructor(
    readonly code: string,
    readonly changed: string[] = [],
  ) {
    super(code);
  }
}

async function post(url: string, body: object): Promise<ActionResult> {
  let res: Response;
  try {
    res = await fetch(url, {
      method: 'POST',
      // application/json is also part of the CSRF protection: the server
      // rejects anything else.
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body),
    });
  } catch {
    throw new ActionError('network');
  }
  const data = (await res.json().catch(() => ({}))) as Partial<ActionResult> & { error?: string };
  if (res.status === 401) reportUnauthorized();
  if (!res.ok) throw new ActionError(data.error ?? 'unavailable', data.changed ?? []);
  return { at: data.at ?? '', changed: data.changed ?? [] };
}

const seg = encodeURIComponent;

export function revivePod(namespace: string, pod: string, allowOrphan: boolean): Promise<ActionResult> {
  return post(`/api/pods/${seg(namespace)}/${seg(pod)}/revive`, { allowOrphan });
}

export function restartApp(namespace: string, key: string): Promise<ActionResult> {
  return post(`/api/apps/${seg(namespace)}/${seg(key)}/restart`, {});
}

export function dismissApp(namespace: string, key: string, confirm: string): Promise<ActionResult> {
  return post(`/api/apps/${seg(namespace)}/${seg(key)}/dismiss`, { confirm });
}

export function renewCertificate(namespace: string, name: string): Promise<ActionResult> {
  return post(`/api/certificates/${seg(namespace)}/${seg(name)}/renew`, {});
}
