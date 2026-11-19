// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { LoginScreen } from './LoginScreen';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

/** Replaces fetch with one canned answer to POST /api/login. */
function answer(status: number, body: object = {}) {
  const fetch = vi.fn(async () => new Response(status === 204 ? null : JSON.stringify(body), { status }));
  vi.stubGlobal('fetch', fetch);
  return fetch;
}

async function submit(password: string) {
  const user = userEvent.setup();
  const field = screen.getByLabelText('Hasło');
  await user.type(field, password);
  await user.keyboard('{Enter}');
}

describe('LoginScreen', () => {
  it('has a focused password field a password manager understands', () => {
    render(<LoginScreen onLogin={() => {}} />);
    const field = screen.getByLabelText('Hasło');
    expect(field.getAttribute('type')).toBe('password');
    expect(field.getAttribute('autocomplete')).toBe('current-password');
    expect(document.activeElement).toBe(field);
  });

  it('logs in and sends the password as JSON', async () => {
    const fetch = answer(204);
    const onLogin = vi.fn();
    render(<LoginScreen onLogin={onLogin} />);
    await submit('zielony smok bojowy');

    expect(onLogin).toHaveBeenCalledOnce();
    const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('/api/login');
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' });
    expect(JSON.parse(init.body as string)).toEqual({ password: 'zielony smok bojowy' });
  });

  it.each([
    [401, { error: 'bad_password' }, 'Złe hasło. Spróbuj jeszcze raz.'],
    [429, { error: 'too_many_attempts', retryAfter: 600 }, 'Za dużo nieudanych prób. Spróbuj ponownie za 10 min.'],
  ])('reports HTTP %i in the message window', async (status, body, want) => {
    answer(status, body);
    const onLogin = vi.fn();
    render(<LoginScreen onLogin={onLogin} />);
    await submit('nie to hasło');

    expect(onLogin).not.toHaveBeenCalled();
    expect(await screen.findByText(want)).toBeTruthy();
    expect(screen.getByRole('status').textContent).toContain(want);
    // The field is cleared for the next try.
    expect((screen.getByLabelText('Hasło') as HTMLInputElement).value).toBe('');
  });

  it('says when the session expired', () => {
    render(<LoginScreen onLogin={() => {}} expired />);
    expect(screen.getByRole('status').textContent).toContain('Sesja wygasła');
  });
});
