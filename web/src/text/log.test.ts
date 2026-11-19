import { describe, expect, it } from 'vitest';
import type { CertView, LogEntry } from '../api/types';
import { formatDate, formatDaysUntil, formatLogTime } from './format';
import { certLine, logLine } from './log';

const entry = (over: Partial<LogEntry>): LogEntry => ({
  at: '2026-11-19T21:52:00Z',
  kind: 'warning',
  severity: 'failed',
  appId: '',
  appName: '',
  initials: '',
  colorIndex: null,
  node: '',
  object: '',
  reason: '',
  note: '',
  count: 1,
  level: '',
  action: '',
  error: '',
  changed: [],
  ...over,
});

describe('logLine', () => {
  it.each([
    [{ kind: 'promoted', appName: 'LogiQ', level: '1.4.2', object: 'deployment/logiq-api' }, 'LogiQ awansował na poziom 1.4.2', 'deployment/logiq-api, nowa wersja obrazu'],
    [{ kind: 'renewed', appName: 'LogiQ', object: 'deployment/logiq-api' }, 'LogiQ odnowił siły', 'deployment/logiq-api, te same pody od nowa'],
    [{ kind: 'crashed', object: 'pod/logiq-api-x2kq8', count: 7, note: 'Back-off restarting failed container' }, 'logiq-api-x2kq8 padł po raz 7.', 'Back-off restarting failed container'],
    [{ kind: 'crashed', object: 'pod/a', count: 1, reason: 'BackOff' }, 'a padł', 'BackOff'],
    [{ kind: 'rising', object: 'pod/a', note: 'Pulling image "x"' }, 'a wstaje', 'Pulling image "x"'],
    [{ kind: 'noRoom', object: 'pod/a', note: '0/1 nodes' }, 'a czeka na miejsce w obozie', '0/1 nodes'],
    [{ kind: 'nodeJoined', node: 'm920q', object: 'node/m920q' }, 'm920q dołączył do obozu', 'node/m920q'],
    [{ kind: 'nodeNotReady', node: 'm920q', object: 'node/m920q' }, 'm920q nie odpowiada', 'node/m920q'],
    [{ kind: 'warning', object: 'pod/a', reason: 'FailedMount', note: 'MountVolume failed' }, 'pod/a: FailedMount', 'MountVolume failed'],
    [{ kind: 'action', action: 'revive', object: 'pod/a', severity: 'ok' }, 'a wskrzeszony', 'pod usunięty i utworzony od nowa'],
    [{ kind: 'action', action: 'dismiss', appName: 'gamelogg', changed: ['deployment/gamelogg-web'], severity: 'ok' }, 'gamelogg opuścił drużynę', 'usunięto gamelogg-web'],
    [{ kind: 'action', action: 'renew', object: 'certificate/kursy-tls', severity: 'ok' }, 'Ochrona kursy-tls odnowiona na żądanie', 'z panelu'],
    [{ kind: 'action', action: 'restart', appName: 'LogiQ', severity: 'failed', error: 'forbidden' }, 'Nie udało się: LogiQ odnowił siły', 'błąd: forbidden'],
  ] as [Partial<LogEntry>, string, string][])('%j', (over, text, detail) => {
    expect(logLine(entry(over))).toEqual({ text, detail });
  });
});

describe('certLine', () => {
  const now = new Date(2026, 10, 19, 12, 0);
  const cert = (over: Partial<CertView>): CertView => ({ namespace: 'ns', name: 'c', notAfter: null, state: 'valid', reason: '', ...over });

  it.each([
    [{ state: 'valid', notAfter: new Date(2027, 0, 14, 10).toISOString() }, 'Ochrona do 14 stycznia 2027', 'ok', false],
    [{ state: 'valid', notAfter: new Date(2026, 11, 24, 10).toISOString() }, 'Ochrona do 24 grudnia', 'ok', false],
    [{ state: 'expiring', notAfter: new Date(2026, 10, 25, 6).toISOString() }, 'Ochrona wygasa za 6 dni', 'pending', true],
    [{ state: 'expired' }, 'Ochrona wygasła', 'failed', true],
    [{ state: 'failing', reason: 'Failed' }, 'Ochrona nie działa: Failed', 'failed', true],
    [{ state: 'pending' }, 'Ochrona w przygotowaniu', 'pending', false],
  ] as [Partial<CertView>, string, string, boolean][])('%j', (over, text, tone, renewable) => {
    expect(certLine(cert(over), now)).toEqual({ text, tone, renewable });
  });
});

describe('time and dates', () => {
  const now = new Date(2026, 10, 19, 22, 0);
  it('shows the clock for today and words for older entries', () => {
    expect(formatLogTime(new Date(2026, 10, 19, 21, 52), now)).toBe('21:52');
    expect(formatLogTime(new Date(2026, 10, 18, 21, 52), now)).toBe('wczoraj');
    expect(formatLogTime(new Date(2026, 10, 13, 9, 0), now)).toBe('6 dni temu');
  });
  it('rounds days up', () => {
    expect(formatDaysUntil(new Date(now.getTime() + 5.2 * 86_400_000), now)).toBe('6 dni');
    expect(formatDaysUntil(new Date(now.getTime() + 3_600_000), now)).toBe('1 dzień');
    expect(formatDate(new Date(2026, 0, 14), now)).toBe('14 stycznia');
  });
});
